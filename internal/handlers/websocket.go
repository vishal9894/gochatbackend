package handlers

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"chat-backend/internal/config"
	"chat-backend/internal/models"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/websocket"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type Client struct {
	ID     string
	Conn   *websocket.Conn
	Send   chan []byte
	Rooms  map[string]bool
	Hub    *Hub
	mu     sync.Mutex
}

type Hub struct {
	Clients    map[*Client]bool
	Register   chan *Client
	Unregister chan *Client
	Broadcast  chan MessagePayload
	Rooms      map[string]map[*Client]bool
	mu         sync.RWMutex
	roomsCol   *mongo.Collection
	msgsCol    *mongo.Collection
	usersCol   *mongo.Collection
}

type MessagePayload struct {
	Type             string  `json:"type"`
	RoomID           string  `json:"room_id,omitempty"`
	UserID           string  `json:"user_id,omitempty"`
	Content          string  `json:"content,omitempty"`
	SenderName       string  `json:"sender_name,omitempty"`
	MessageID        string  `json:"message_id,omitempty"`
	ParentMessageID  string  `json:"parent_message_id,omitempty"`
	ParentContent    string  `json:"parent_content,omitempty"`
	ParentSenderName string  `json:"parent_sender_name,omitempty"`
	CreatedAt        string  `json:"created_at,omitempty"`
	Client           *Client `json:"-"`
}

var hub *Hub
var hubOnce sync.Once

func GetHub(db *mongo.Database) *Hub {
	hubOnce.Do(func() {
		hub = &Hub{
			Clients:    make(map[*Client]bool),
			Register:   make(chan *Client),
			Unregister: make(chan *Client),
			Broadcast:  make(chan MessagePayload),
			Rooms:      make(map[string]map[*Client]bool),
			roomsCol:   db.Collection("rooms"),
			msgsCol:    db.Collection("messages"),
			usersCol:   db.Collection("users"),
		}
		go hub.Run()
	})
	return hub
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.Register:
			h.mu.Lock()
			h.Clients[client] = true
			h.mu.Unlock()
			log.Printf("Client registered: %s", client.ID)

		case client := <-h.Unregister:
			h.mu.Lock()
			if _, ok := h.Clients[client]; ok {
				client.mu.Lock()
				for roomID := range client.Rooms {
					if clients, ok := h.Rooms[roomID]; ok {
						delete(clients, client)
						if len(clients) == 0 {
							delete(h.Rooms, roomID)
						}
					}
				}
				client.mu.Unlock()
				delete(h.Clients, client)
				close(client.Send)
				log.Printf("Client unregistered: %s", client.ID)
			}
			h.mu.Unlock()

		case payload := <-h.Broadcast:
			h.handlePayload(payload)
		}
	}
}

func (h *Hub) handlePayload(payload MessagePayload) {
	switch payload.Type {
	case "join_room":
		h.joinRoom(payload)
	case "leave_room":
		h.leaveRoom(payload)
	case "send_message":
		h.saveAndBroadcast(payload)
	case "typing":
		h.broadcastToRoom(payload, payload.RoomID)
	case "deleted":
		h.broadcastDeleted(payload)
	}
}

func (h *Hub) joinRoom(payload MessagePayload) {
	if payload.RoomID == "" {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.Rooms[payload.RoomID] == nil {
		h.Rooms[payload.RoomID] = make(map[*Client]bool)
	}
	if payload.Client != nil {
		if _, ok := h.Clients[payload.Client]; ok {
			payload.Client.mu.Lock()
			payload.Client.Rooms[payload.RoomID] = true
			payload.Client.mu.Unlock()
			h.Rooms[payload.RoomID][payload.Client] = true
		}
		return
	}
	for client := range h.Clients {
		if client.ID == payload.UserID {
			client.mu.Lock()
			client.Rooms[payload.RoomID] = true
			client.mu.Unlock()
			h.Rooms[payload.RoomID][client] = true
		}
	}
}

func (h *Hub) leaveRoom(payload MessagePayload) {
	if payload.RoomID == "" {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if payload.Client != nil {
		payload.Client.mu.Lock()
		delete(payload.Client.Rooms, payload.RoomID)
		payload.Client.mu.Unlock()
		if clients, ok := h.Rooms[payload.RoomID]; ok {
			delete(clients, payload.Client)
			if len(clients) == 0 {
				delete(h.Rooms, payload.RoomID)
			}
		}
		return
	}
	for client := range h.Clients {
		if client.ID == payload.UserID {
			client.mu.Lock()
			delete(client.Rooms, payload.RoomID)
			client.mu.Unlock()
			delete(h.Rooms[payload.RoomID], client)
			if len(h.Rooms[payload.RoomID]) == 0 {
				delete(h.Rooms, payload.RoomID)
			}
		}
	}
}

func (h *Hub) broadcastToRoom(payload MessagePayload, roomID string) {
	data, _ := json.Marshal(payload)
	h.mu.RLock()
	clientsMap := h.Rooms[roomID]
	targets := make([]*Client, 0, len(clientsMap))
	for client := range clientsMap {
		targets = append(targets, client)
	}
	h.mu.RUnlock()

	for _, client := range targets {
		select {
		case client.Send <- data:
		default:
			go func(cl *Client) {
				h.Unregister <- cl
			}(client)
		}
	}
}

func (h *Hub) saveAndBroadcast(payload MessagePayload) {
	ctx := context.Background()
	now := time.Now()

	roomID, err := primitive.ObjectIDFromHex(payload.RoomID)
	if err != nil {
		log.Println("Invalid room ID in WS:", err)
		return
	}
	userID, err := primitive.ObjectIDFromHex(payload.UserID)
	if err != nil {
		log.Println("Invalid user ID in WS:", err)
		return
	}

	var sender models.User
	if err := h.usersCol.FindOne(ctx, bson.M{"_id": userID}).Decode(&sender); err != nil {
		log.Println("Sender not found:", err)
		return
	}

	msg := models.Message{
		RoomID:          roomID,
		SenderID:        userID,
		SenderName:      sender.Username,
		Content:         payload.Content,
		Type:            "text",
		ParentMessageID: nil,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	var parentContent, parentSenderName string
	if payload.ParentMessageID != "" {
		if pid, err := primitive.ObjectIDFromHex(payload.ParentMessageID); err == nil {
			msg.ParentMessageID = &pid
			var parent models.Message
			if err := h.msgsCol.FindOne(ctx, bson.M{"_id": pid}).Decode(&parent); err == nil {
				parentContent = parent.Content
				parentSenderName = parent.SenderName
			}
		}
	}

	res, err := h.msgsCol.InsertOne(ctx, msg)
	if err != nil {
		log.Println("Failed to save message:", err)
		return
	}

	msgID, _ := res.InsertedID.(primitive.ObjectID)
	_, _ = h.roomsCol.UpdateOne(ctx,
		bson.M{"_id": roomID},
		bson.M{"$set": bson.M{"last_message_at": now, "updated_at": now}},
	)

	out := MessagePayload{
		Type:             "message",
		RoomID:           payload.RoomID,
		UserID:           payload.UserID,
		Content:          payload.Content,
		SenderName:       sender.Username,
		MessageID:        msgID.Hex(),
		ParentMessageID:  payload.ParentMessageID,
		ParentContent:    parentContent,
		ParentSenderName: parentSenderName,
		CreatedAt:        now.UTC().Format(time.RFC3339Nano),
	}

	h.broadcastToRoom(out, payload.RoomID)
}

func (h *Hub) broadcastDeleted(payload MessagePayload) {
	out := MessagePayload{
		Type:      "deleted",
		RoomID:    payload.RoomID,
		UserID:    payload.UserID,
		MessageID: payload.MessageID,
	}
	h.broadcastToRoom(out, payload.RoomID)
}

func (c *Client) writePump() {
	for message := range c.Send {
		if err := c.Conn.WriteMessage(websocket.TextMessage, message); err != nil {
			log.Println("Write error:", err)
			c.Hub.Unregister <- c
			return
		}
	}
}

func (c *Client) readPump() {
	defer func() {
		c.Hub.Unregister <- c
		c.Conn.Close()
	}()

	for {
		var payload MessagePayload
		if err := c.Conn.ReadJSON(&payload); err != nil {
			if websocket.IsUnexpectedCloseError(err) {
				log.Println("Read error:", err)
			}
			return
		}
		payload.UserID = c.ID
		payload.Client = c
		c.Hub.Broadcast <- payload
	}
}

type WSHandler struct {
	db   *mongo.Database
	cfg  *config.Config
}

func NewWSHandler(db *mongo.Database, cfg *config.Config) *WSHandler {
	return &WSHandler{db: db, cfg: cfg}
}

func (h *WSHandler) Handle(c *gin.Context) {
	tokenStr := c.Query("token")
	if tokenStr == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "token required"})
		return
	}

	token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return []byte(h.cfg.JWTSecret), nil
	})
	if err != nil || !token.Valid {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
		return
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid claims"})
		return
	}
	userID, ok := claims["user_id"].(string)
	if !ok || userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid subject"})
		return
	}

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Println("WS upgrade error:", err)
		return
	}

	hub := GetHub(h.db)
	client := &Client{
		ID:     userID,
		Conn:   conn,
		Send:   make(chan []byte, 256),
		Rooms:  make(map[string]bool),
		Hub:    hub,
	}

	hub.Register <- client

	go client.writePump()
	client.readPump()
}
