package ws

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

const (
	pongWait   = 60 * time.Second
	pingPeriod = 54 * time.Second
)

// WSMessage represents the envelope for all WebSocket messages
type WSMessage struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

// HandlerFunc is the signature for message handlers
type HandlerFunc func(ctx context.Context, wsHandler *WsHandler, senderID string, payload json.RawMessage) error

type WsHandler struct {
	userRegistry map[string]chan []byte
	registryMu   sync.RWMutex
	handlers     map[string]HandlerFunc
}

func NewWsHandler() *WsHandler {
	return &WsHandler{
		userRegistry: make(map[string]chan []byte),
		handlers:     make(map[string]HandlerFunc),
	}
}

// Register adds a handler for a specific message type
func (wsHandler *WsHandler) Register(messageType string, handler HandlerFunc) {
	wsHandler.handlers[messageType] = handler
}

// SendToUser attempts to send a message to a connected user.
func (wsHandler *WsHandler) SendToUser(userID string, message []byte) bool {
	wsHandler.registryMu.RLock()
	ch, ok := wsHandler.userRegistry[userID]
	wsHandler.registryMu.RUnlock()

	if ok {
		select {
		case ch <- message:
			return true
		default:
			log.Printf("User %s channel full", userID)
			return false
		}
	}
	return false
}

// SendJSON is a helper that marshals the payload into a WSMessage envelope and sends it
func (wsHandler *WsHandler) SendJSON(userID string, msgType string, payload interface{}) bool {
	envelope := struct {
		Type    string      `json:"type"`
		Payload interface{} `json:"payload"`
	}{
		Type:    msgType,
		Payload: payload,
	}

	msgBytes, err := json.Marshal(envelope)
	if err != nil {
		log.Printf("Error marshaling envelope for %s to user %s: %v", msgType, userID, err)
		return false
	}

	return wsHandler.SendToUser(userID, msgBytes)
}

func (wsHandler *WsHandler) Handler(w http.ResponseWriter, r *http.Request) {
	userId := r.URL.Query().Get("userId")

	if userId == "" {
		log.Println("Upgrade error, no userId provided")
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("Websocket upgrade error", err)
		return
	}

	send := make(chan []byte, 256)

	wsHandler.registryMu.Lock()
	wsHandler.userRegistry[userId] = send
	wsHandler.registryMu.Unlock()

	log.Printf("User connected: userId=%s", userId)

	go wsHandler.writePump(conn, send)
	go wsHandler.readPump(conn, send, userId)
}

func (wsHandler *WsHandler) readPump(conn *websocket.Conn, send chan []byte, userId string) {
	defer func() {
		conn.Close()
		wsHandler.registryMu.Lock()
		delete(wsHandler.userRegistry, userId)
		wsHandler.registryMu.Unlock()
	}()

	conn.SetReadLimit(4096)
	conn.SetReadDeadline(time.Now().Add(pongWait))
	conn.SetPongHandler(func(string) error {
		conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, r, err := conn.NextReader()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("error: %v", err)
			}
			break
		}

		var msg WSMessage
		if err := json.NewDecoder(r).Decode(&msg); err != nil {
			log.Printf("Decode error: %v", err)
			continue
		}

		if handler, ok := wsHandler.handlers[msg.Type]; ok {
			ctx := context.Background()
			if err := handler(ctx, wsHandler, userId, msg.Payload); err != nil {
				log.Printf("Error handling message type '%s': %v", msg.Type, err)
			}
		} else {
			log.Printf("No handler for message type: %s", msg.Type)
		}
	}
}

func (wsHandler *WsHandler) writePump(conn *websocket.Conn, send chan []byte) {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		conn.Close()
	}()

	for {
		select {
		case message, ok := <-send:
			conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			if err := conn.WriteMessage(websocket.TextMessage, message); err != nil {
				return
			}

		case <-ticker.C:
			conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
