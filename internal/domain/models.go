package domain

import (
	"sync"

	"github.com/gorilla/websocket"
)

type Player struct {
	Conn *websocket.Conn
	Name string
	Role string
}

type Room struct {
	ID      string
	Players map[*websocket.Conn]*Player
	State   string
	Hero    string
	SpyName string
	Mutex   sync.Mutex
}

type Message struct {
	Type    string `json:"type"`
	RoomID  string `json:"roomId,omitempty"`
	Name    string `json:"name,omitempty"`
	Payload any    `json:"payload,omitempty"`
}
