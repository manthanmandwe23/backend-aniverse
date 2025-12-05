package controllers

import (
	"context"
	"encoding/json"
	"log"
	"math"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"animecommunityproject/middleware"
	"animecommunityproject/models"
	"animecommunityproject/utils"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Global collection handle

// ========== Create Poll ==========


func CreatePoll(w http.ResponseWriter, r *http.Request) {
	// Role check
	roleCtx := r.Context().Value(middleware.RoleKey)
	roleStr, _ := roleCtx.(string)
	if roleStr != "admin" && roleStr != "creator" {
		utils.SendErr(w, http.StatusForbidden, "not authorized to create polls")
		return
	}

	// Parse payload
	var req struct {
		Question  string   `json:"question"`
		Options   []string `json:"options"`
		Scope     string   `json:"scope,omitempty"`   // e.g. "global" | "community" | "anime"
		ScopeID   string   `json:"scopeId,omitempty"` // hex id when scope == "community" or "anime"
		ExpiresIn int      `json:"expiresIn,omitempty"` // minutes
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.Options) < 2 {
		utils.SendErr(w, http.StatusBadRequest, "invalid poll data (need question + >=2 options)")
		return
	}

	creatorHex, ok := r.Context().Value(middleware.UserIDKey).(string)
	if !ok || creatorHex == "" {
		utils.SendErr(w, http.StatusUnauthorized, "auth required")
		return
	}
	creatorOID, err := primitive.ObjectIDFromHex(creatorHex)
	if err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid creator id")
		return
	}

	// Prepare scopeID if provided
	var scopeOID *primitive.ObjectID
	if req.ScopeID != "" {
		oid, err := primitive.ObjectIDFromHex(req.ScopeID)
		if err != nil {
			utils.SendErr(w, http.StatusBadRequest, "invalid scopeId")
			return
		}
		scopeOID = &oid
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	// If community-scoped, verify community exists and (if private) user is member
	if req.Scope == "community" {
		if scopeOID == nil {
			utils.SendErr(w, http.StatusBadRequest, "scopeId required for community polls")
			return
		}
		var comm models.Community
		if err := Community.FindOne(ctx, bson.M{"_id": *scopeOID}).Decode(&comm); err != nil {
			utils.SendErr(w, http.StatusNotFound, "community not found")
			return
		}
		// if private community, user must be a member
		if comm.IsPrivate {
			ok, err := IsUserMemberOfCommunity(ctx, creatorOID, *scopeOID)
			if err != nil {
				utils.SendErr(w, http.StatusInternalServerError, "failed to verify community membership")
				return
			}
			if !ok {
				utils.SendErr(w, http.StatusForbidden, "you must join the community to create a poll")
				return
			}
		}
	}

	// Build poll document (keeps shape similar to your original)
	var expiresAt *time.Time
	if req.ExpiresIn > 0 {
		t := time.Now().Add(time.Duration(req.ExpiresIn) * time.Minute)
		expiresAt = &t
	}

	poll := models.Poll{
		ID:         primitive.NewObjectID(),
		Question:   req.Question,
		Options:    req.Options,
		VoteCounts: make([]int, len(req.Options)), // start zeros
		CreatedBy:  creatorOID,
		Scope:      req.Scope,
		ScopeID:    scopeOID,
		IsActive:   true,
		CreatedAt:  time.Now(),
		ExpiresAt:  expiresAt,
	}

	// Insert poll synchronously (so client gets confirmed DB write)
	insertCtx, insertCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer insertCancel()
	_, err = Poll.InsertOne(insertCtx, poll)
	if err != nil {
		log.Println("CreatePoll: insert error:", err)
		utils.SendErr(w, http.StatusInternalServerError, "failed to create poll")
		return
	}

	// AFTER successful insert: async notify relevant users (non-blocking to caller)
	// For community-scoped polls: notify community members.
	// We run notifications in a separate goroutine. Inside it we use a WaitGroup to do notifications concurrently.
	if req.Scope == "community" && scopeOID != nil {
		// Why use a goroutine here?
        // // Because creating and inserting a notification into the database is not an urgent operation for the 
        // main request.
        // We can safely perform it in the background, without making the user wait.
        // For example:
        // User likes a post → notification can be saved in background while response is sent immediately.
        // This improves performance and responsiveness.
		//here outer goroutien gives instant reply to creator of the poll that poll created successfully and inner goroutien send instant replies or notification to members of community about the poll
		go func(commID primitive.ObjectID, p models.Poll, creator primitive.ObjectID) {
			// short-lived context for notification work
			nctx, ncancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer ncancel()

			var comm models.Community
			if err := Community.FindOne(nctx, bson.M{"_id": commID}).Decode(&comm); err != nil {
				log.Println("CreatePoll: failed to load community for notifications:", err)
				return
			}

			// Notify each member concurrently
			var wg sync.WaitGroup
			for _, member := range comm.Members {
				// skip notifying the creator themselves
				if member == creator {
					continue
				}
				wg.Add(1)
				go func(m primitive.ObjectID) {
					defer wg.Done()
					// Using CreateNotification helper (non-blocking internal implementation expected)
					CreateNotification(m, creator, "poll", "New poll: "+p.Question, "in-app", &p.ID)
				}(member)
			}
			wg.Wait()
			log.Printf("CreatePoll: notifications sent for poll %s (community %s)\n", p.ID.Hex(), commID.Hex())
		}(*scopeOID, poll, creatorOID)
	}

	// Success: respond with created poll (or minimal info)
	utils.SendSuccess(w, "poll created successfully", map[string]interface{}{
		"poll_id": poll.ID.Hex(),
		"question": poll.Question,
		"options":poll.Options,
		"scope": poll.Scope,
		"scope_id": func() string {
			if poll.ScopeID != nil {
				return poll.ScopeID.Hex()
			}
			return ""
		}(),
		"expires_at": poll.ExpiresAt,
	})
}


// ========== Get All Polls ==========


// GetPolls - GET /api/polls?scope=community&scopeId=...&search=...&page=1&limit=10&active=true
func GetPolls(w http.ResponseWriter, r *http.Request) {
	// query params
	scope := strings.TrimSpace(r.URL.Query().Get("scope"))
	scopeIDStr := strings.TrimSpace(r.URL.Query().Get("scopeId"))
	search := strings.TrimSpace(r.URL.Query().Get("search"))
	pageStr := r.URL.Query().Get("page")
	limitStr := r.URL.Query().Get("limit")
	activeStr := strings.TrimSpace(r.URL.Query().Get("active")) // "true"/"false" or empty

	// pagination defaults
	page := 1
	limit := 10
	if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
		page = p
	}
	if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
		limit = l
	}
	skip := (page - 1) * limit

	// build filter
	filter := bson.M{}
	if scope != "" {
		filter["scope"] = scope
	}
	if scopeIDStr != "" {
		if oid, err := primitive.ObjectIDFromHex(scopeIDStr); err == nil {
			filter["scope_id"] = oid
		} else {
			utils.SendErr(w, http.StatusBadRequest, "invalid scopeId")
			return
		}
	}
	if search != "" {
		filter["question"] = bson.M{"$regex": search, "$options": "i"}
	}
	if activeStr != "" {
		if activeStr == "true" {
			filter["is_active"] = true
		} else if activeStr == "false" {
			filter["is_active"] = false
		}
	} else {
		// default: only active polls
		filter["is_active"] = true
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	opts := options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}}).SetSkip(int64(skip)).SetLimit(int64(limit))
	cur, err := Poll.Find(ctx, filter, opts)
	if err != nil {
		log.Println("GetPolls: find error:", err)
		utils.SendErr(w, http.StatusInternalServerError, "failed to fetch polls")
		return
	}
	defer cur.Close(ctx)

	var polls []models.Poll
	if err := cur.All(ctx, &polls); err != nil {
		log.Println("GetPolls: decode error:", err)
		utils.SendErr(w, http.StatusInternalServerError, "failed to decode polls")
		return
	}

	total, err := Poll.CountDocuments(ctx, filter)
	if err != nil {
		log.Println("GetPolls: count error:", err)
		utils.SendErr(w, http.StatusInternalServerError, "failed to count polls")
		return
	}

	// Build lightweight summary list with latest vote counts (aggregate counts from Vote collection)
	// We'll fetch vote counts grouped by poll/option for the returned poll IDs.
	pollIDs := make([]primitive.ObjectID, 0, len(polls))
	for _, p := range polls {
		pollIDs = append(pollIDs, p.ID)
	}                                                                              
	// map[pollID] -> []int (option counts)
	countsMap := map[string][]int{}
	if len(pollIDs) > 0 {
		// aggregation: match poll_id in list, group by poll_id and option_id
		match := bson.M{"poll_id": bson.M{"$in": pollIDs}}
		pipeline := mongo.Pipeline{
			{{Key: "$match", Value: match}},
			{{Key: "$group", Value: bson.M{
				"_id": bson.M{"poll": "$poll_id", "option": "$option_id"},
				"count": bson.M{"$sum": 1},
			}}},
		}

		curAgg, err := Vote.Aggregate(ctx, pipeline)
		if err == nil {
			defer curAgg.Close(ctx)
			var rows []bson.M
			err := curAgg.All(ctx, &rows);
			if err == nil {
				// convert into counts map
				for _, row := range rows {
					idObj := row["_id"].(primitive.M)
					pollId := idObj["poll"].(primitive.ObjectID).Hex()
					opt := int(idObj["option"].(int32))
					cnt := int(row["count"].(int32))

					arr, ok := countsMap[pollId]
					if !ok {
						// find poll to get options length
						var optsLen int
						for _, p := range polls {
							if p.ID.Hex() == pollId {
								optsLen = len(p.Options)
								break
							}
						}
						if optsLen == 0 {
							// fallback
							optsLen = opt + 1
						}
						arr = make([]int, optsLen)
					}
					// ensure capacity
					if opt >= len(arr) {
						newArr := make([]int, opt+1)
						copy(newArr, arr)
						arr = newArr
					}
					arr[opt] = cnt
					countsMap[pollId] = arr
				}
			}
		} else {
			// non-fatal: log and continue — we'll fallback to poll.VoteCounts if present
			log.Println("GetPolls: Vote.Aggregate error:", err)
		}
	}

	// build response items
	items := make([]map[string]interface{}, 0, len(polls))
	for _, p := range polls {
		vc := p.VoteCounts
		if cm, ok := countsMap[p.ID.Hex()]; ok {
			// prefer aggregated authoritative counts
			vc = cm
		}
		items = append(items, map[string]interface{}{
			"id":         p.ID.Hex(),
			"question":   p.Question,
			"options":    p.Options,
			"voteCounts": vc,
			"totalVotes": p.TotalVotes, // may be slightly out of sync; frontend can sum voteCounts
			"scope":      p.Scope,
			"scopeId": func() string {
				if p.ScopeID != nil {
					return p.ScopeID.Hex()
				}
				return ""
			}(),
			"isActive": p.IsActive,
			"expiresAt": p.ExpiresAt,
			"createdAt": p.CreatedAt,
		})
	}

	utils.SendSuccess(w, "ok", map[string]interface{}{
		"items": items,
		"page":  page,
		"limit": limit,
		"total": total,
		"pages": int(math.Ceil(float64(total) / float64(limit))),
	})
}


// ========== Get Poll By ID ==========
// GetPollByID - GET /api/polls/{id}
// Returns full poll details, authoritative vote counts (from Vote collection) and if requester already voted.
func GetPollByID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]
	if id == "" {
		utils.SendErr(w, http.StatusBadRequest, "poll id required")
		return
	}
	pollOID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid poll id")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	var poll models.Poll
	if err := Poll.FindOne(ctx, bson.M{"_id": pollOID}).Decode(&poll); err != nil {
		if err == mongo.ErrNoDocuments {
			utils.SendErr(w, http.StatusNotFound, "poll not found")
			return
		}
		log.Println("GetPollByID: find error:", err)
		utils.SendErr(w, http.StatusInternalServerError, "database error")
		return
	}

	// Get authoritative counts from Vote collection
// MongoDB Aggregation Pipeline is like a series of data processing steps that transform your documents — similar to an assembly line in a factory.
// // Each stage in the pipeline takes the output of the previous stage, does some work (filter, sort, group, etc.), and passes it to the next stage.
// Think of it like this:
// Data → [Stage 1] → [Stage 2] → [Stage 3] → Final Result
// Imagine you have a box of fruits 🍎🍌🍊
// You want to:
// Pick only apples (filter)
// Group apples by color (group)
// Count how many in each color (count)
// That’s exactly what an aggregation pipeline does — each step processes data and passes it forward.

// here what we are doing the poll we are fetching their will be and question and some options for user to choose like 3 options so how may user choose option 1 and how many choose option 2 for couting this we are using mongodb aggregation pipeline

// in database poll data is stored in this way
// {
//   "_id": ObjectId("64f..."),
//   "question": "Which opening rocks?",
//   "options": ["We Are!", "Guren no Yumiya", "We Go!"],
//   "vote_counts": [10, 23, 5],        // optional cached counts
//   "total_votes": 38,                 // optional cached total
//   "created_by": ObjectId("..."),
//   "scope": "community",
//   "scope_id": ObjectId("..."),
//   "is_active": true,
//   "created_at": ISODate("2025-10-01T10:00:00Z"),
//   "expires_at": ISODate("2025-10-03T10:00:00Z")
// }
// in poll collection

// and vote data is store in this way
// whenever  user will select or choose option data will get store in vote collection 
// // votes collection — one document per user vote, if 10 user select 10 options 10 data entry will be done in votecollection that is what means to be one document per user vote
// {
//   "_id": ObjectId("..."),
//   "poll_id": ObjectId("64f..."),   // reference to poll._id
//   "user_id": ObjectId("user..."),
//   "option_id": 1,                  // index of chosen option
//   "voted_at": ISODate("2025-10-01T12:34:56Z")
// }

// here we have to check how may people vote or choose specific option and how we do that by iterating through vote collection's documents and firstly comparing "poll_id" by using "$match" we will fetch number of document with this pollid suppose we fetch 20 document with id matches this "poll_id" so this means total 20 people voted , then we will group them by using  "$group" on the basis of "$option_id"(means 1, 2, 3 like option 1 , 2 or 3) and then we will count how many people choose option 1 which means how may document form 20 document we fetched have option_id=1 (menas option 1) and how many have option_id= (menas option 2) we will group then and will count no. of documents by using "count" then we have to run pipeline aggregation through vote collection therefore we done Vote.Aggregate(ctx, agg)

// so this part is just finding document and grouping it but after this is done we need to strore count like of how many people choose option 1, 2 or 3 
// // so this is where else part comes in action if aggregation (menas finding document, sorting it and grouping it ) goes successfully then we
// We create an integer slice to store the number of votes for each option.
// counts := make([]int, len(poll.Options))
// For example, if poll options are:
// [ "Naruto", "Luffy", "Goku" ],
// then initially:
// counts = [0, 0, 0]
// for cur.Next(ctx) { := This loops through each result returned from the aggregation pipeline.
// Each document (row) looks like this:
// { "_id": 0, "count": 10 }
// to loop through we need ID which will option_id and count therefore we done
// var row struct {
	// ID    int32 `bson:"_id"`
	// Count int32 `bson:"count"`
// }
// 
// if int(row.ID) >= len(counts) {
	// newc := make([]int, int(row.ID)+1)
	// copy(newc, counts)
	// counts = newc
// }
// 
// This part just makes sure that if (by mistake) row.ID is greater than the current slice size,
// we expand the slice so it doesn’t panic.
// Example:
// // If the poll has 3 options but somehow row.ID = 3 (invalid index), we make a bigger slice [0,0,0,0] to safely store it.
// It’s a safety guard against bad data.
// counts[int(row.ID)] = int(row.Count):= then we insert it in slice, row.ID = 1, row.Count = 20
// counts → [0, 20, 0]

// poll.VoteCounts = counts
// Once we finish looping through all results, we attach the built counts array to the poll object.
// Now poll.VoteCounts = [10, 20, 5] (for example)

// recompute total votes
// total := 0
// for _, c := range counts {
	// total += c
// }
// poll.TotalVotes = total
// We sum up all the vote counts to get the total number of votes in that poll.
// Example:
// counts = [10, 20, 5]
// total = 10 + 20 + 5 = 35
// poll.TotalVotes = 35

	agg := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{"poll_id": pollOID}}},
		{{Key: "$group", Value: bson.M{
			"_id":   "$option_id",
			"count": bson.M{"$sum": 1},
		}}},
	}
	cur, err := Vote.Aggregate(ctx, agg)
	if err != nil {
		log.Println("GetPollByID: Vote.Aggregate error:", err)
		// fallback to poll.VoteCounts
	} else {
		defer cur.Close(ctx)
		counts := make([]int, len(poll.Options))
		for cur.Next(ctx) {
			var row struct {
				ID    int32 `bson:"_id"`
				Count int32 `bson:"count"`
			}
			if err := cur.Decode(&row); err == nil {
				// ensure slice large enough
				if int(row.ID) >= len(counts) {
					newc := make([]int, int(row.ID)+1)
					copy(newc, counts)
					counts = newc
				}
				counts[int(row.ID)] = int(row.Count)
			}
		}
		poll.VoteCounts = counts
		// recompute total votes
		total := 0
		for _, c := range counts {
			total += c
		}
		poll.TotalVotes = total
	}

	// Check if current user already voted and what option
	// userVoted → keeps track of whether this logged-in user already voted on this poll.
//    userOption → stores which option index they chose.
//    Default is -1 (means “has not voted”).
	 var userVoted bool
	var userOption int = -1
	uidCtx := r.Context().Value(middleware.UserIDKey)
	if uidCtx != nil {
		userHex, ok := uidCtx.(string);
		 if ok && userHex != "" {
			userOID, err := primitive.ObjectIDFromHex(userHex); 
			if err == nil {
				var v models.Vote
				err := Vote.FindOne(ctx, bson.M{"poll_id": pollOID, "user_id": userOID}).Decode(&v)
				if err == nil {
					userVoted = true
					userOption = v.OptionID
				}
			}
		}
	}

	utils.SendSuccess(w, "ok", map[string]interface{}{
		"poll": map[string]interface{}{
			"_id":         poll.ID.Hex(),
			"question":   poll.Question,
			"options":    poll.Options,
			"voteCounts": poll.VoteCounts,
			"totalVotes": poll.TotalVotes,
			"scope":      poll.Scope,
			"scopeId": func() string {
				if poll.ScopeID != nil {
					return poll.ScopeID.Hex()
				}
				return ""
			}(),
			"isActive":  poll.IsActive,
			"expiresAt": poll.ExpiresAt,
			"createdAt": poll.CreatedAt,
		},
		"userVoted":  userVoted,
		"userOption": userOption,
	})
}
// ========== Vote On Poll ==========
// VoteOnPoll allows any authenticated user to vote on an active poll safely with concurrency control.
func VoteOnPoll(w http.ResponseWriter, r *http.Request) {
	userHex, ok := r.Context().Value(middleware.UserIDKey).(string)
	if !ok || userHex == "" {
		utils.SendErr(w, http.StatusUnauthorized, "authentication required")
		return
	}
	userOID, _ := primitive.ObjectIDFromHex(userHex)

	var req struct {
		PollID   string `json:"pollId"`
		OptionID int    `json:"optionId"` // index of selected option
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid request")
		return
	}

	if req.PollID == "" || req.OptionID < 0 {
		utils.SendErr(w, http.StatusBadRequest, "pollId and valid optionId required")
		return
	}

	pollOID, err := primitive.ObjectIDFromHex(req.PollID)
	if err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid poll id")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	var poll models.Poll
	if err := Poll.FindOne(ctx, bson.M{"_id": pollOID, "is_active": true}).Decode(&poll); err != nil {
		utils.SendErr(w, http.StatusNotFound, "poll not found or inactive")
		return
	}

	// Expired check
	if poll.ExpiresAt != nil && time.Now().After(*poll.ExpiresAt) {
		utils.SendErr(w, http.StatusForbidden, "poll has expired")
		return
	}

	// Invalid option index check
	if req.OptionID >= len(poll.Options) {
		utils.SendErr(w, http.StatusBadRequest, "invalid option index")
		return
	}

	// Prevent double-voting by checking previous votes
	voteKey := bson.M{"poll_id": pollOID, "user_id": userOID}
	count, _ := Vote.CountDocuments(ctx, voteKey)
	if count > 0 {
		utils.SendErr(w, http.StatusConflict, "you already voted on this poll")
		return
	}

	// Save vote atomically
	voteDoc := models.Vote{
		ID:        primitive.NewObjectID(),
		PollID:    pollOID,
		UserID:    userOID,
		OptionID:  req.OptionID,
		VotedAt:   time.Now(),
	}
	_, err = Vote.InsertOne(ctx, voteDoc)
	if mongo.IsDuplicateKeyError(err) { // pseudo helper; check driver error code 11000
    utils.SendErr(w, http.StatusConflict, "you already voted on this poll")
    return
}
	if err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to save vote")
		return
	}

	// ✅ Concurrency-safe update using goroutine + WaitGroup + mutex
	var wg sync.WaitGroup
	var mu sync.Mutex

	wg.Add(1)
	go func() {
		defer wg.Done()

		updateCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		mu.Lock()
		defer mu.Unlock()

		_, err := Poll.UpdateOne(updateCtx,
			bson.M{"_id": pollOID},
			bson.M{
				"$inc": bson.M{
					"vote_counts." + strconv.Itoa(req.OptionID): 1,
					"total_votes": 1,
				},
			},
		)
		if err != nil {
			log.Println("VoteOnPoll: failed to update poll counts:", err)
		}
	}()

	wg.Wait()

	utils.SendSuccess(w, "vote recorded", map[string]interface{}{
		"poll_id":   req.PollID,
		"option_id": req.OptionID,
	})
}

// ========== Delete Poll ==========
func DeletePoll(w http.ResponseWriter, r *http.Request) {
	role := r.Context().Value(middleware.RoleKey)
	if role != "admin" {
		utils.SendErr(w, http.StatusForbidden, "only admin can delete polls")
		return
	}

	id := mux.Vars(r)["id"]
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid poll id")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	_, err = Poll.UpdateOne(ctx, bson.M{"_id": objID}, bson.M{"$set": bson.M{"is_active": false}})
	if err != nil {
		utils.SendErr(w, http.StatusInternalServerError, "failed to delete poll")
		return
	}

	utils.SendSuccess(w, "poll deleted", nil)
}

// ========== Background Goroutine: Auto Deactivate Expired Polls ==========
func StartPollExpiryWorker(ctx context.Context) {
	log.Println("📢 Poll expiry worker started...")

	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("📢 Poll expiry worker stopping (context cancelled)")
			return

		case <-ticker.C:
			checkAndExpirePolls(ctx)
		}
	}
}

// Helper function to expire polls
func checkAndExpirePolls(ctx context.Context) {
	now := time.Now()

	filter := bson.M{
		"expires_at": bson.M{"$lte": now},
		"is_active":  true,
	}
	update := bson.M{
		"$set": bson.M{"is_active": false, "closed_at": now},
	}

	res, err := Poll.UpdateMany(ctx, filter, update)
	if err != nil {
		log.Printf("⚠️ checkAndExpirePolls: error: %v\n", err)
		return
	}

	if res.ModifiedCount > 0 {
		log.Printf("✅ Expired %d polls\n", res.ModifiedCount)
	}
}



















