package room

import (
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

type Peer struct {
	ID   string
	Conn *websocket.Conn
}

type Room struct {
	ID        string
	Peers     map[string]*Peer
	CreatedAt time.Time
	mu        sync.RWMutex
}

type Manager struct {
	rooms map[string]*Room
	mu    sync.RWMutex
}

func NewManager() *Manager {
	return &Manager{
		rooms: make(map[string]*Room),
	}
}

func (m *Manager) CreateRoom() *Room {
	m.mu.Lock()
	defer m.mu.Unlock()

	room := &Room{
		ID:        uuid.New().String(),
		Peers:     make(map[string]*Peer),
		CreatedAt: time.Now(),
	}
	m.rooms[room.ID] = room
	return room
}

func (m *Manager) GetRoom(id string) *Room {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.rooms[id]
}

func (m *Manager) GetOrCreateRoom(id string) *Room {
	m.mu.Lock()
	defer m.mu.Unlock()

	if room, exists := m.rooms[id]; exists {
		return room
	}

	room := &Room{
		ID:        id,
		Peers:     make(map[string]*Peer),
		CreatedAt: time.Now(),
	}
	m.rooms[id] = room
	return room
}

func (m *Manager) DeleteRoom(id string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.rooms, id)
}

func (r *Room) AddPeer(conn *websocket.Conn) *Peer {
	r.mu.Lock()
	defer r.mu.Unlock()

	peer := &Peer{
		ID:   uuid.New().String(),
		Conn: conn,
	}
	r.Peers[peer.ID] = peer
	return peer
}

func (r *Room) RemovePeer(peerID string) int {
	r.mu.Lock()
	defer r.mu.Unlock()

	delete(r.Peers, peerID)
	return len(r.Peers)
}

func (r *Room) GetPeerIDs() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	ids := make([]string, 0, len(r.Peers))
	for id := range r.Peers {
		ids = append(ids, id)
	}
	return ids
}

func (r *Room) GetPeer(id string) *Peer {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.Peers[id]
}

func (r *Room) Broadcast(senderID string, message []byte) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for id, peer := range r.Peers {
		if id != senderID {
			peer.Conn.WriteMessage(websocket.TextMessage, message)
		}
	}
}

func (r *Room) PeerCount() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.Peers)
}
