package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"dailyreport/internal/auth"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins for development
	},
}

type Client struct {
	UserID string
	Role   string
	Conn   *websocket.Conn
	Send   chan []byte
}

type Hub struct {
	clients    map[*Client]bool
	userToClient map[string][]*Client
	broadcast  chan []byte
	register   chan *Client
	unregister chan *Client
	mu         sync.Mutex
}

var WSHub = Hub{
	clients:      make(map[*Client]bool),
	userToClient: make(map[string][]*Client),
	broadcast:    make(chan []byte),
	register:     make(chan *Client),
	unregister:   make(chan *Client),
}

func (h *Hub) BroadcastJSON(eventType string, data interface{}) {
	payload, _ := json.Marshal(map[string]interface{}{
		"type": eventType,
		"data": data,
	})
	select {
	case h.broadcast <- payload:
	default:
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client] = true
			h.userToClient[client.UserID] = append(h.userToClient[client.UserID], client)
			h.mu.Unlock()
		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.Send)
				// Remove from userToClient map
				clients := h.userToClient[client.UserID]
				for i, c := range clients {
					if c == client {
						h.userToClient[client.UserID] = append(clients[:i], clients[i+1:]...)
						break
					}
				}
			}
			h.mu.Unlock()
		case message := <-h.broadcast:
			h.mu.Lock()
			for client := range h.clients {
				select {
				case client.Send <- message:
				default:
					close(client.Send)
					delete(h.clients, client)
				}
			}
			h.mu.Unlock()
		}
	}
}

func (h *Hub) BroadcastToRole(role string, eventType string, data interface{}) {
	payload, _ := json.Marshal(map[string]interface{}{
		"type": eventType,
		"data": data,
	})
	h.mu.Lock()
	defer h.mu.Unlock()
	for client := range h.clients {
		if client.Role == role {
			select {
			case client.Send <- payload:
			default:
				log.Println("Failed to send message to client")
			}
		}
	}
}

func (h *Hub) SendToUser(userID string, eventType string, data interface{}) {
	payload, _ := json.Marshal(map[string]interface{}{
		"type": eventType,
		"data": data,
	})
	h.mu.Lock()
	defer h.mu.Unlock()
	if clients, ok := h.userToClient[userID]; ok {
		for _, client := range clients {
			select {
			case client.Send <- payload:
			default:
			}
		}
	}
}

func HandleWebSocket(c *gin.Context) {
	// Identity verification (Token is passed as query param for WS)
	token := c.Query("token")
	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	claims, err := auth.ValidateToken(token)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
		return
	}

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("Upgrade error: %v", err)
		return
	}

	client := &Client{
		UserID: claims.UserID,
		Role:   claims.Role,
		Conn:   conn,
		Send:   make(chan []byte, 256),
	}

	WSHub.register <- client

	// Start reader and writer
	go client.writePump()
	go client.readPump()
}

func (c *Client) readPump() {
	defer func() {
		WSHub.unregister <- c
		c.Conn.Close()
	}()
	for {
		_, _, err := c.Conn.ReadMessage()
		if err != nil {
			break
		}
	}
}

func (c *Client) writePump() {
	defer func() {
		c.Conn.Close()
	}()
	for {
		message, ok := <-c.Send
		if !ok {
			c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
			return
		}
		w, err := c.Conn.NextWriter(websocket.TextMessage)
		if err != nil {
			return
		}
		w.Write(message)
		if err := w.Close(); err != nil {
			return
		}
	}
}
