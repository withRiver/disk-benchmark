// Package websocket provides WebSocket connection management and message broadcasting.
package websocket

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins for development
	},
}

// MessageType represents the type of WebSocket message.
type MessageType string

const (
	MessageTypeProgress MessageType = "progress"
	MessageTypeMetrics  MessageType = "metrics"
	MessageTypeStatus   MessageType = "status"
	MessageTypeError    MessageType = "error"
	MessageTypeResult   MessageType = "result"
	// Cleanup message types
	MessageTypeCleanupProgress MessageType = "cleanup_progress"
	MessageTypeCleanupResult   MessageType = "cleanup_result"
	MessageTypeCleanupError    MessageType = "cleanup_error"
	MessageTypeCleanupCancelled MessageType = "cleanup_cancelled"
)

// Message represents a WebSocket message.
type Message struct {
	Type    MessageType `json:"type"`
	TaskID  string      `json:"task_id"`
	Payload interface{} `json:"payload"`
}

// ProgressPayload represents progress update data.
type ProgressPayload struct {
	Phase           string  `json:"phase"`
	CurrentStep     int     `json:"current_step"`
	TotalSteps      int     `json:"total_steps"`
	PercentComplete float64 `json:"percent_complete"`
	Message         string  `json:"message"`
}

// MetricsPayload represents real-time metrics data.
type MetricsPayload struct {
	Timestamp       time.Time `json:"timestamp"`
	CurrentBandwidth float64  `json:"current_bandwidth_mbps,omitempty"`
	CurrentIOPS     float64   `json:"current_iops,omitempty"`
	CurrentLatency  float64   `json:"current_latency_us,omitempty"`
	BytesProcessed  int64     `json:"bytes_processed"`
	ElapsedSeconds  float64   `json:"elapsed_seconds"`
}

// StatusPayload represents task status change.
type StatusPayload struct {
	Status    string `json:"status"`
	Message   string `json:"message,omitempty"`
	ErrorCode string `json:"error_code,omitempty"`
}

// Client represents a WebSocket client connection.
type Client struct {
	hub      *Hub
	conn     *websocket.Conn
	send     chan []byte
	taskID   string // Optional: subscribe to specific task
	mu       sync.Mutex
}

// Hub maintains the set of active clients and broadcasts messages.
type Hub struct {
	clients    map[*Client]bool
	broadcast  chan []byte
	register   chan *Client
	unregister chan *Client
	mu         sync.RWMutex
}

// NewHub creates a new Hub instance.
func NewHub() *Hub {
	return &Hub{
		clients:    make(map[*Client]bool),
		broadcast:  make(chan []byte, 256),
		register:   make(chan *Client),
		unregister: make(chan *Client),
	}
}

// Run starts the hub's main loop.
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client] = true
			h.mu.Unlock()
			log.Printf("WebSocket client connected, total: %d", len(h.clients))

		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.send)
			}
			h.mu.Unlock()
			log.Printf("WebSocket client disconnected, total: %d", len(h.clients))

		case message := <-h.broadcast:
			h.mu.RLock()
			for client := range h.clients {
				select {
				case client.send <- message:
				default:
					close(client.send)
					delete(h.clients, client)
				}
			}
			h.mu.RUnlock()
		}
	}
}

// BroadcastMessage sends a message to all connected clients.
func (h *Hub) BroadcastMessage(msg Message) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	h.broadcast <- data
	return nil
}

// BroadcastToTask sends a message to clients subscribed to a specific task.
func (h *Hub) BroadcastToTask(taskID string, msg Message) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	h.mu.RLock()
	defer h.mu.RUnlock()

	for client := range h.clients {
		// Send to all clients or clients subscribed to this task
		if client.taskID == "" || client.taskID == taskID {
			select {
			case client.send <- data:
			default:
				// Client buffer full, skip
			}
		}
	}
	return nil
}

// SendProgress sends a progress update for a task.
func (h *Hub) SendProgress(taskID string, payload ProgressPayload) error {
	return h.BroadcastToTask(taskID, Message{
		Type:    MessageTypeProgress,
		TaskID:  taskID,
		Payload: payload,
	})
}

// SendMetrics sends real-time metrics for a task.
func (h *Hub) SendMetrics(taskID string, payload MetricsPayload) error {
	return h.BroadcastToTask(taskID, Message{
		Type:    MessageTypeMetrics,
		TaskID:  taskID,
		Payload: payload,
	})
}

// SendStatus sends a status change for a task.
func (h *Hub) SendStatus(taskID, status, message string) error {
	return h.BroadcastToTask(taskID, Message{
		Type:   MessageTypeStatus,
		TaskID: taskID,
		Payload: StatusPayload{
			Status:  status,
			Message: message,
		},
	})
}

// SendError sends an error message for a task.
func (h *Hub) SendError(taskID, errorCode, message string) error {
	return h.BroadcastToTask(taskID, Message{
		Type:   MessageTypeError,
		TaskID: taskID,
		Payload: StatusPayload{
			Status:    "error",
			Message:   message,
			ErrorCode: errorCode,
		},
	})
}

// HandleWebSocket handles WebSocket upgrade and client connection.
func (h *Hub) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}

	// Get optional task ID from query parameter
	taskID := r.URL.Query().Get("task_id")

	client := &Client{
		hub:    h,
		conn:   conn,
		send:   make(chan []byte, 256),
		taskID: taskID,
	}

	h.register <- client

	// Start goroutines for reading and writing
	go client.writePump()
	go client.readPump()
}

// readPump pumps messages from the WebSocket connection to the hub.
func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	c.conn.SetReadLimit(512)
	c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}

		// Handle incoming messages (e.g., subscribe to task)
		var msg struct {
			Action string `json:"action"`
			TaskID string `json:"task_id"`
		}
		if err := json.Unmarshal(message, &msg); err == nil {
			if msg.Action == "subscribe" && msg.TaskID != "" {
				c.mu.Lock()
				c.taskID = msg.TaskID
				c.mu.Unlock()
			}
		}
	}
}

// writePump pumps messages from the hub to the WebSocket connection.
func (c *Client) writePump() {
	ticker := time.NewTicker(30 * time.Second)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			w, err := c.conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)

			// Add queued messages to the current WebSocket message
			n := len(c.send)
			for i := 0; i < n; i++ {
				w.Write([]byte{'\n'})
				w.Write(<-c.send)
			}

			if err := w.Close(); err != nil {
				return
			}

		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// ClientCount returns the number of connected clients.
func (h *Hub) ClientCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}
