package controllers

import (
	"animecommunityproject/middleware"
	"animecommunityproject/models"
	"animecommunityproject/utils"
	"context"
	"encoding/json"
	"net/http"

	"sync"
	"time"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func CreatePoll1(w http.ResponseWriter, r *http.Request) {
    rolectx:= r.Context().Value(middleware.RoleKey).(string)
	if rolectx!="admin" && rolectx!="creator"{
		utils.SendErr(w, http.StatusBadRequest, "only admin or creator can create poll")
		return
	}

	var req struct{
		Question  string   `json:"question"`
        Options   []string `json:"options"`
        Scope     string   `json:"scope,omitempty"`   
        ScopeID   string   `json:"scopeId,omitempty"` 
        ExpiresIn int      `json:"expiresIn,omitempty"`
	}
	_=json.NewDecoder(r.Body).Decode(&req)

	useridctx:=r.Context().Value(middleware.UserIDKey).(string)
	creatorid,_:= primitive.ObjectIDFromHex(useridctx)

	var scopeid *primitive.ObjectID
	if req.ScopeID!=""{
		oid,err:=primitive.ObjectIDFromHex(req.ScopeID)
		if err==nil{
			scopeid=&oid
		}
	}

	ctx, cancle:=context.WithTimeout(context.Background(), 10*time.Second)
	defer cancle()

	if req.Scope=="community"{
		if scopeid==nil{
			utils.SendErr(w, http.StatusUnauthorized, "scope id is required")
			return
		}

		var commun models.Community
		err:=Community.FindOne(ctx, bson.M{"_id":scopeid}).Decode(&commun)
		if err!=nil{
			utils.SendErr(w, http.StatusNotFound, "community not found")
			return
		}

		if commun.IsPrivate{
			ok,err:=IsUserMemberOfCommunity(ctx, creatorid, *scopeid)
			if err!=nil{
				utils.SendErr(w, http.StatusUnauthorized, "failed to verify community membership")
                return
			}
			if !ok{
				utils.SendErr(w, http.StatusUnauthorized, "joined community to create poll")
                return
			}
		}
	}
    
	var expires *time.Time
	if req.ExpiresIn>0{
        t := time.Now().Add(time.Duration(req.ExpiresIn)*time.Minute)
		expires=&t
	}

	polls:=models.Poll{
		ID: primitive.NewObjectID(),
		Question: req.Question,
		Options: req.Options,
		VoteCounts: make([]int,len(req.Options) ),
		CreatedBy: creatorid,
		Scope: req.Scope,
		ScopeID: scopeid,
		IsActive: true,
		CreatedAt: time.Now().UTC(),
		ExpiresAt: expires,
	}
    
	insertctx, insertcancle:=context.WithTimeout(context.Background(), 10*time.Second)
    defer insertcancle()
	_,err:=Poll.InsertOne(insertctx, polls)
	if err!=nil{
	    utils.SendErr(w, http.StatusNotFound, "unable to create poll")
	    return
    }
    
	if req.Scope=="community" &&  scopeid!=nil{
		go func(commid primitive.ObjectID, p models.Poll, creator primitive.ObjectID) {
            ctx, cancle:=context.WithTimeout(context.Background(), 10*time.Second)
            defer cancle()

			var commun models.Community
			err:=Community.FindOne(ctx, bson.M{"_id":scopeid}).Decode(&commun)
			if err!=nil{
				utils.SendErr(w, http.StatusInternalServerError, "unable to find community")
				return
			}

			var wg sync.WaitGroup

			for _, v:= range commun.Members{
				wg.Add(1)
				if v==creator{
					continue
				}
				go func(m primitive.ObjectID) {
					defer wg.Done()
					CreateNotification(m, creator, "poll", "New Poll", "in-app", &p.ID)
				}(v)
			}
			wg.Wait()
		}(*scopeid, polls, creatorid)
	}

	utils.SendSuccess(w, "poll created successfuly", map[string]interface{}{
		"poll_id":polls.ID.Hex(),
		"question":polls.Question,
		"options":polls.Options,
		"scope":polls.Scope,
		"scope_id":func () string {
			    if polls.ScopeID!=nil{
					return polls.ScopeID.Hex()
				}
				return ""
		   }(),
		"expires_at":polls.ExpiresAt,   
	})

}

func GetPollByID1(w http.ResponseWriter, r *http.Request)  {
	userctx:= r.Context().Value(middleware.UserIDKey).(string)
	userId,_:=primitive.ObjectIDFromHex(userctx)

	vars:=mux.Vars(r)
	id:= vars["_id"]
	if id==""{
		utils.SendErr(w , http.StatusBadRequest, "post id is required")
		return
	}
    
	pollid,_:=primitive.ObjectIDFromHex(id)

	ctx, cancle:=context.WithTimeout(context.Background(), 10*time.Second)
	defer cancle()
	
	var poll models.Poll
	_=Poll.FindOne(ctx, bson.M{"_id":pollid}).Decode(&poll)

	agg:=mongo.Pipeline{
		{{Key: "$match", Value: bson.M{"poll_id":pollid}}},
		{{Key: "$group", Value: bson.M{
			"_id":"$option_id",
			"count":bson.M{"$sum":1},
		}}},
	}

	cur, err:=Vote.Aggregate(ctx, agg)
	if err!=nil{
      utils.SendErr(w , http.StatusBadRequest, "failed to aggregate")
	  return
	}else{
		defer cur.Close(ctx)
		counts:= make([]int, len(poll.Options))
		for cur.Next(ctx){
            var req struct{
				ID int32 `json:"_id"`
				Count int32 `json:"count"`
			}
			err:=json.NewDecoder(r.Body).Decode(&req)
			if err==nil{
				if int(req.ID)>=len(counts){
					newsl:=make([]int, int(req.ID)+1)
					copy(newsl, counts)
					counts=newsl
				}
				counts[int(req.ID)]=int(req.Count)
			}
		}
        poll.VoteCounts=counts
		total:=0
		for _,v:=range counts{
			total+=v
		}
		poll.TotalVotes=total
	}

	var userVoted bool
	var userOption int=-1
	var vote models.Vote
	err=Vote.FindOne(ctx, bson.M{"poll_id":pollid, "user_id":userId}).Decode(&vote)
	if err==nil{
		userVoted=true
		userOption=vote.OptionID
	}

	utils.SendSuccess(w, "ok", map[string]interface{}{
		"poll":map[string]interface{}{
           "_id":poll.ID.Hex(),
		   "question":poll.Question,
		   "options":poll.Options,
		   "vote_counts":poll.VoteCounts,
		   "total_votes":poll.TotalVotes,
		   "scope":poll.Scope,
		   "scope_id":func () string {
			  if poll.ScopeID!=nil{
				return poll.ScopeID.Hex()
			  }
			  return ""
		   }(),
           "is_active":poll.IsActive,
		   "created_at":poll.CreatedAt,
		   "expiresAt":poll.ExpiresAt,
		},
		"userVoted":userVoted,
		"userOption":userOption,
	})


}








