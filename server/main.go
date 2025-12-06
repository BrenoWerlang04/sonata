package main

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type Message struct {
	Type    string      `json:"type"`
	Payload interface{} `json:"payload"`
}

type Room struct {
	ID            string                    `json:"id"`
	OwnerID       string                    `json:"ownerId"`
	Name          string                    `json:"name"`
	Clients       map[*Client]bool          `json:"-"`
	PendingUsers  map[string]*PendingUser   `json:"-"`
	Participants  []string                  `json:"participants"`
	CurrentSlide  int                       `json:"currentSlide"`
	Slides        []Slide                   `json:"slides"`
	IsActive      bool                      `json:"isActive"`
	CreatedAt     time.Time                 `json:"createdAt"`
	mu            sync.RWMutex
}

type Slide struct {
	ID          string           `json:"id"`
	Theme       string           `json:"theme"`
	Words       map[string]int   `json:"words"`
	IsFinished  bool             `json:"isFinished"`
}

type PendingUser struct {
	Username string
	Conn     *websocket.Conn
}

type Client struct {
	ID       string
	Username string
	Conn     *websocket.Conn
	Room     *Room
	IsOwner  bool
}

type Hub struct {
	rooms      map[string]*Room
	register   chan *Client
	unregister chan *Client
	mu         sync.RWMutex
}

var hub = &Hub{
	rooms:      make(map[string]*Room),
	register:   make(chan *Client),
	unregister: make(chan *Client),
}

func (h *Hub) run() {
	for {
		select {
		case client := <-h.register:
			if client.Room != nil {
				client.Room.mu.Lock()
				client.Room.Clients[client] = true
				client.Room.mu.Unlock()
			}
		case client := <-h.unregister:
			if client.Room != nil {
				client.Room.mu.Lock()
				if _, ok := client.Room.Clients[client]; ok {
					delete(client.Room.Clients, client)
					client.Conn.Close()
				}
				client.Room.mu.Unlock()
			}
		}
	}
}

func (r *Room) broadcast(message Message) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	data, _ := json.Marshal(message)
	for client := range r.Clients {
		err := client.Conn.WriteMessage(websocket.TextMessage, data)
		if err != nil {
			log.Printf("Error broadcasting to client: %v", err)
		}
	}
}

func (r *Room) broadcastToPending(message Message) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	data, _ := json.Marshal(message)
	for _, pending := range r.PendingUsers {
		err := pending.Conn.WriteMessage(websocket.TextMessage, data)
		if err != nil {
			log.Printf("Error broadcasting to pending user: %v", err)
		}
	}
}

func createRoomHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name   string   `json:"name"`
		Themes []string `json:"themes"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	roomID := generateRoomCode()
	ownerID := uuid.New().String()

	slides := make([]Slide, len(req.Themes))
	for i, theme := range req.Themes {
		slides[i] = Slide{
			ID:     uuid.New().String(),
			Theme:  theme,
			Words:  make(map[string]int),
			IsFinished: false,
		}
	}

	room := &Room{
		ID:           roomID,
		OwnerID:      ownerID,
		Name:         req.Name,
		Clients:      make(map[*Client]bool),
		PendingUsers: make(map[string]*PendingUser),
		Participants: make([]string, 0),
		CurrentSlide: 0,
		Slides:       slides,
		IsActive:     true,
		CreatedAt:    time.Now(),
	}

	hub.mu.Lock()
	hub.rooms[roomID] = room
	hub.mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"roomId":  roomID,
		"ownerId": ownerID,
		"room":    room,
	})
}

func generateRoomCode() string {
	const charset = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	code := make([]byte, 6)
	for i := range code {
		code[i] = charset[time.Now().UnixNano()%int64(len(charset))]
		time.Sleep(time.Nanosecond)
	}
	return string(code)
}

func wsHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println(err)
		return
	}

	handleWebSocket(conn)
}

func handleWebSocket(conn *websocket.Conn) {
	var client *Client
	defer func() {
		if client != nil && client.Room != nil {
			hub.unregister <- client
		} else {
			conn.Close()
		}
	}()

	for {
		var msg Message
		err := conn.ReadJSON(&msg)
		if err != nil {
			log.Printf("Error reading message: %v", err)
			break
		}

		switch msg.Type {
		case "join_as_owner":
			payload := msg.Payload.(map[string]interface{})
			roomID := payload["roomId"].(string)
			ownerID := payload["ownerId"].(string)
			username := payload["username"].(string)

			hub.mu.RLock()
			room, exists := hub.rooms[roomID]
			hub.mu.RUnlock()

			if !exists || room.OwnerID != ownerID {
				conn.WriteJSON(Message{Type: "error", Payload: "Invalid room or owner ID"})
				return
			}

			client = &Client{
				ID:       ownerID,
				Username: username,
				Conn:     conn,
				Room:     room,
				IsOwner:  true,
			}

			hub.register <- client

			conn.WriteJSON(Message{
				Type:    "joined",
				Payload: map[string]interface{}{
					"room":    room,
					"isOwner": true,
				},
			})

		case "request_join":
			payload := msg.Payload.(map[string]interface{})
			roomID := payload["roomId"].(string)
			username := payload["username"].(string)

			hub.mu.RLock()
			room, exists := hub.rooms[roomID]
			hub.mu.RUnlock()

			if !exists {
				conn.WriteJSON(Message{Type: "error", Payload: "Room not found"})
				return
			}

			userID := uuid.New().String()
			room.mu.Lock()
			room.PendingUsers[userID] = &PendingUser{
				Username: username,
				Conn:     conn,
			}
			room.mu.Unlock()

			room.broadcast(Message{
				Type: "pending_user",
				Payload: map[string]interface{}{
					"userId":   userID,
					"username": username,
				},
			})

			client = &Client{
				ID:       userID,
				Username: username,
				Conn:     conn,
				Room:     room,
				IsOwner:  false,
			}

		case "approve_user":
			if client == nil || !client.IsOwner {
				continue
			}

			payload := msg.Payload.(map[string]interface{})
			userID := payload["userId"].(string)

			client.Room.mu.Lock()
			if pending, ok := client.Room.PendingUsers[userID]; ok {
				approvedClient := &Client{
					ID:       userID,
					Username: pending.Username,
					Conn:     pending.Conn,
					Room:     client.Room,
					IsOwner:  false,
				}

				client.Room.Clients[approvedClient] = true
				client.Room.Participants = append(client.Room.Participants, pending.Username)
				delete(client.Room.PendingUsers, userID)
				client.Room.mu.Unlock()

				pending.Conn.WriteJSON(Message{
					Type: "approved",
					Payload: map[string]interface{}{
						"room": client.Room,
					},
				})

				client.Room.broadcast(Message{
					Type: "user_joined",
					Payload: map[string]interface{}{
						"username": pending.Username,
					},
				})
			} else {
				client.Room.mu.Unlock()
			}

		case "reject_user":
			if client == nil || !client.IsOwner {
				continue
			}

			payload := msg.Payload.(map[string]interface{})
			userID := payload["userId"].(string)

			client.Room.mu.Lock()
			if pending, ok := client.Room.PendingUsers[userID]; ok {
				pending.Conn.WriteJSON(Message{Type: "rejected", Payload: "Access denied"})
				pending.Conn.Close()
				delete(client.Room.PendingUsers, userID)
			}
			client.Room.mu.Unlock()

		case "submit_word":
			if client == nil || client.IsOwner {
				continue
			}

			payload := msg.Payload.(map[string]interface{})
			word := payload["word"].(string)

			client.Room.mu.Lock()
			if client.Room.CurrentSlide < len(client.Room.Slides) {
				slide := &client.Room.Slides[client.Room.CurrentSlide]
				slide.Words[word]++
				client.Room.mu.Unlock()

				client.Room.broadcast(Message{
					Type: "word_update",
					Payload: map[string]interface{}{
						"slideId": slide.ID,
						"words":   slide.Words,
					},
				})
			} else {
				client.Room.mu.Unlock()
			}

		case "next_slide":
			if client == nil || !client.IsOwner {
				continue
			}

			client.Room.mu.Lock()
			if client.Room.CurrentSlide < len(client.Room.Slides) {
				client.Room.Slides[client.Room.CurrentSlide].IsFinished = true
				client.Room.CurrentSlide++
			}
			currentSlide := client.Room.CurrentSlide
			client.Room.mu.Unlock()

			client.Room.broadcast(Message{
				Type: "slide_changed",
				Payload: map[string]interface{}{
					"currentSlide": currentSlide,
				},
			})

		case "prev_slide":
			if client == nil || !client.IsOwner {
				continue
			}

			client.Room.mu.Lock()
			if client.Room.CurrentSlide > 0 {
				client.Room.CurrentSlide--
				client.Room.Slides[client.Room.CurrentSlide].IsFinished = false
			}
			currentSlide := client.Room.CurrentSlide
			client.Room.mu.Unlock()

			client.Room.broadcast(Message{
				Type: "slide_changed",
				Payload: map[string]interface{}{
					"currentSlide": currentSlide,
				},
			})

		case "end_session":
			if client == nil || !client.IsOwner {
				continue
			}

			client.Room.mu.Lock()
			client.Room.IsActive = false
			client.Room.mu.Unlock()

			client.Room.broadcast(Message{
				Type:    "session_ended",
				Payload: map[string]interface{}{
					"room": client.Room,
				},
			})
		}
	}
}

func getRoomHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	roomID := vars["id"]

	hub.mu.RLock()
	room, exists := hub.rooms[roomID]
	hub.mu.RUnlock()

	if !exists {
		http.Error(w, "Room not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(room)
}

func main() {
	go hub.run()

	r := mux.NewRouter()
	r.HandleFunc("/api/rooms", createRoomHandler).Methods("POST")
	r.HandleFunc("/api/rooms/{id}", getRoomHandler).Methods("GET")
	r.HandleFunc("/ws", wsHandler)

	r.PathPrefix("/").Handler(http.FileServer(http.Dir("../client/public")))

	log.Println("Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
