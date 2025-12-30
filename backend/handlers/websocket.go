package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	"video-chat/room"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins for development
	},
}

type Message struct {
	Type   string          `json:"type"`
	RoomID string          `json:"roomId,omitempty"`
	PeerID string          `json:"peerId,omitempty"`
	Data   json.RawMessage `json:"data,omitempty"`
}

type RoomStateMessage struct {
	Type   string   `json:"type"`
	PeerID string   `json:"peerId"`
	Peers  []string `json:"peers"`
}

type PeerEventMessage struct {
	Type   string `json:"type"`
	PeerID string `json:"peerId"`
}

type SignalMessage struct {
	Type     string          `json:"type"`
	FromPeer string          `json:"fromPeer"`
	ToPeer   string          `json:"toPeer,omitempty"`
	Data     json.RawMessage `json:"data"`
}

type WebSocketHandler struct {
	manager *room.Manager
}

func NewWebSocketHandler(manager *room.Manager) *WebSocketHandler {
	return &WebSocketHandler{manager: manager}
}

func (h *WebSocketHandler) HandleConnection(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}
	defer conn.Close()

	var currentRoom *room.Room
	var currentPeer *room.Peer

	defer func() {
		if currentRoom != nil && currentPeer != nil {
			remaining := currentRoom.RemovePeer(currentPeer.ID)

			// Notify others that peer left
			leftMsg, _ := json.Marshal(PeerEventMessage{
				Type:   "peer_left",
				PeerID: currentPeer.ID,
			})
			currentRoom.Broadcast(currentPeer.ID, leftMsg)

			// Delete room if empty
			if remaining == 0 {
				h.manager.DeleteRoom(currentRoom.ID)
				log.Printf("Room %s deleted (empty)", currentRoom.ID)
			}

			log.Printf("Peer %s left room %s", currentPeer.ID, currentRoom.ID)
		}
	}()

	for {
		_, messageBytes, err := conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}

		var msg Message
		if err := json.Unmarshal(messageBytes, &msg); err != nil {
			log.Printf("Invalid message: %v", err)
			continue
		}

		switch msg.Type {
		case "join":
			roomID := msg.RoomID
			if roomID == "" {
				// Create new room
				roomID = uuid.New().String()
			}

			currentRoom = h.manager.GetOrCreateRoom(roomID)
			currentPeer = currentRoom.AddPeer(conn)

			// Get existing peers (excluding self)
			existingPeers := []string{}
			for _, id := range currentRoom.GetPeerIDs() {
				if id != currentPeer.ID {
					existingPeers = append(existingPeers, id)
				}
			}

			// Send room state to joining peer
			stateMsg, _ := json.Marshal(RoomStateMessage{
				Type:   "room_state",
				PeerID: currentPeer.ID,
				Peers:  existingPeers,
			})
			conn.WriteMessage(websocket.TextMessage, stateMsg)

			// Notify existing peers
			joinedMsg, _ := json.Marshal(PeerEventMessage{
				Type:   "peer_joined",
				PeerID: currentPeer.ID,
			})
			currentRoom.Broadcast(currentPeer.ID, joinedMsg)

			log.Printf("Peer %s joined room %s (total: %d)", currentPeer.ID, roomID, currentRoom.PeerCount())

		case "signal":
			if currentRoom == nil || currentPeer == nil {
				continue
			}

			targetPeer := currentRoom.GetPeer(msg.PeerID)
			if targetPeer == nil {
				continue
			}

			signalMsg, _ := json.Marshal(SignalMessage{
				Type:     "signal",
				FromPeer: currentPeer.ID,
				Data:     msg.Data,
			})
			targetPeer.Conn.WriteMessage(websocket.TextMessage, signalMsg)

		case "leave":
			// Will be handled by defer
			return
		}
	}
}

func (h *WebSocketHandler) HandleCreateRoom(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	room := h.manager.CreateRoom()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"roomId": room.ID,
	})

	log.Printf("Room %s created", room.ID)
}
