package controllers

import (
	"animecommunityproject/middleware"
	models "animecommunityproject/models"
	"animecommunityproject/utils"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)




type Client struct {
	conn       *websocket.Conn
	send       chan []byte
	userID     primitive.ObjectID
	community  primitive.ObjectID
}

type Room struct {
	id      primitive.ObjectID
	clients map[*Client]bool
	mu      sync.RWMutex
}

type ChatHub struct {
	rooms map[primitive.ObjectID]*Room
	mu    sync.RWMutex
}

var hub *ChatHub

func InitChatHub() {
	hub = &ChatHub{rooms: make(map[primitive.ObjectID]*Room)}
}

func (h *ChatHub) getOrCreateRoom(id primitive.ObjectID) *Room {
	h.mu.Lock()
	defer h.mu.Unlock()
	if r, ok := h.rooms[id]; ok {
		return r
	}
	r := &Room{id: id, clients: make(map[*Client]bool)}
	h.rooms[id] = r
	return r
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true }, // dev; tighten in prod
}

type incomingMsg struct {
	Type string `json:"type"` // "message" (future: "typing", etc.)
	Body string `json:"body"`
}

type outgoingMsg struct {
	Type         string    `json:"type"` // "message" | "system"
	ID           string    `json:"id,omitempty"`
	CommunityID  string    `json:"community_id,omitempty"`
	SenderID     string    `json:"sender_id,omitempty"`
	SenderName   string    `json:"sender_name,omitempty"`
	SenderAvatar string    `json:"sender_avatar,omitempty"`
	Body         string    `json:"body,omitempty"`
	CreatedAt    time.Time `json:"created_at,omitempty"`
}

func CommunityWS(w http.ResponseWriter, r *http.Request) {
	// Auth already handled by WS middleware wrapper
	uidStr, _ := r.Context().Value(middleware.UserIDKey).(string)
	role, _ := r.Context().Value(middleware.RoleKey).(string)

	communityHex := r.URL.Query().Get("community_id")
	if communityHex == "" {
		utils.SendErr(w, http.StatusBadRequest, "missing community_id")
		return
	}
	cid, err := primitive.ObjectIDFromHex(communityHex)
	if err != nil {
		utils.SendErr(w, http.StatusBadRequest, "invalid community_id")
		return
	}
	uid, _ := primitive.ObjectIDFromHex(uidStr)

	// (optional) verify user is member (unless admin)
	if role != "admin" {
		count, _ := Community.CountDocuments(r.Context(), bson.M{"_id": cid, "members": uid})
		if count == 0 {
			utils.SendErr(w, http.StatusForbidden, "join community first")
			return
		}
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	client := &Client{
		conn:      conn,
		send:      make(chan []byte, 64),
		userID:    uid,
		community: cid,
	}

	room := hub.getOrCreateRoom(cid)
	room.mu.Lock()
	room.clients[client] = true
	room.mu.Unlock()

	// spawn write pump
	go func() {
		defer func() {
			room.mu.Lock()
			delete(room.clients, client)
			room.mu.Unlock()
			client.conn.Close()
		}()
		for msg := range client.send {
			if err := client.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}
		}
	}()

	// read loop
	for {
		_, data, err := conn.ReadMessage()
		if err != nil {
			break
		}
		var in incomingMsg
		if err := json.Unmarshal(data, &in); err != nil || in.Type != "message" || in.Body == "" {
			continue
		}

		// fetch light user details for display
		var u models.User
		_ = User.FindOne(r.Context(), bson.M{"_id": uid}).Decode(&u)

		// persist
		msg := models.Message{
			CommunityID:  cid,
			SenderID:     uid,
			SenderName:   u.Username,
			SenderAvatar: u.Avatar,
			Body:         in.Body,
			CreatedAt:    time.Now(),
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		res, err := Messages.InsertOne(ctx, &msg)
		cancel()
		if err != nil {
			log.Println("Messages.InsertOne:", err)
			continue
		}
		oid, _ := res.InsertedID.(primitive.ObjectID)

		out := outgoingMsg{
			Type:         "message",
			ID:           oid.Hex(),
			CommunityID:  cid.Hex(),
			SenderID:     uid.Hex(),
			SenderName:   u.Username,
			SenderAvatar: u.Avatar,
			Body:         msg.Body,
			CreatedAt:    msg.CreatedAt,
		}
		b, _ := json.Marshal(out)

		// broadcast
		room.mu.RLock()
		for c := range room.clients {
			select {
			case c.send <- b:
			default:
				// slow client: drop
			}
		}
		room.mu.RUnlock()
	}
}
