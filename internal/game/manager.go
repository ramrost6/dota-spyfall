package game

import (
	"dota-spyfall/internal/domain"
	"math/rand/v2"
	"sync"

	"github.com/gorilla/websocket"
)

var Heroes = []string{
	"Abaddon", "Alchemist", "Ancient Apparition", "Anti-Mage", "Arc Warden", "Axe",
	"Bane", "Batrider", "Beastmaster", "Bloodseeker", "Bounty Hunter", "Brewmaster", "Bristleback", "Broodmother",
	"Centaur Warrunner", "Chaos Knight", "Chen", "Clinkz", "Clockwerk", "Crystal Maiden",
	"Dark Seer", "Dark Willow", "Dawnbreaker", "Dazzle", "Death Prophet", "Disruptor", "Doom", "Dragon Knight", "Drow Ranger",
	"Earth Spirit", "Earthshaker", "Elder Titan", "Ember Spirit", "Enchantress", "Enigma",
	"Faceless Void",
	"Grimstroke", "Gyrocopter",
	"Hoodwink", "Huskar",
	"Invoker", "Io",
	"Keeper of the Light", "Kunkka",
	"Legion Commander", "Leshrac", "Lich", "Lifestealer", "Lina", "Lion", "Lone Druid", "Luna", "Lycan",
	"Magnus", "Marci", "Mars", "Medusa", "Meepo", "Mirana", "Monkey King", "Morphling", "Muerta",
	"Naga Siren", "Nature's Prophet", "Necrophos", "Night Stalker", "Nyx Assassin",
	"Ogre Magi", "Omniknight", "Oracle", "Outworld Destroyer",
	"Pangolier", "Phantom Assassin", "Phantom Lancer", "Phoenix", "Primal Beast", "Puck", "Pudge", "Pugna",
	"Queen of Pain",
	"Razor", "Riki", "Ring Master", "Rubick",
	"Sand King", "Shadow Demon", "Shadow Fiend", "Shadow Shaman", "Silencer", "Skywrath Mage", "Slardar", "Slark", "Snapfire", "Sniper", "Spectre", "Spirit Breaker", "Storm Spirit", "Sven",
	"Techies", "Templar Assassin", "Terrorblade", "Tidehunter", "Timbersaw", "Tinker", "Tiny", "Treant Protector", "Troll Warlord", "Tusk",
	"Underlord", "Undying", "Ursa",
	"Vengeful Spirit", "Venomancer", "Viper", "Visage", "Void Spirit",
	"Warlock", "Weaver", "Windranger", "Winter Wyvern", "Witch Doctor", "Wraith King",
	"Zeus",
}

type RoomManager struct {
	Rooms map[string]*domain.Room
	Mutex sync.Mutex
}

func NewRoomManager() *RoomManager {
	return &RoomManager{
		Rooms: make(map[string]*domain.Room),
	}
}

func (m *RoomManager) JoinRoom(roomID string, name string, ws *websocket.Conn) (*domain.Room, *domain.Player) {
	m.Mutex.Lock()
	room, exists := m.Rooms[roomID]
	if !exists {
		room = &domain.Room{ID: roomID, Players: make(map[*websocket.Conn]*domain.Player), State: "LOBBY"}
		m.Rooms[roomID] = room
	}
	m.Mutex.Unlock()

	player := &domain.Player{Conn: ws, Name: name}

	room.Mutex.Lock()
	room.Players[ws] = player
	room.Mutex.Unlock()

	m.BroadcastLobby(room)
	return room, player
}

func (m *RoomManager) LeaveRoom(room *domain.Room, ws *websocket.Conn) {
	room.Mutex.Lock()
	delete(room.Players, ws)
	isEmpty := len(room.Players) == 0
	room.Mutex.Unlock()

	if isEmpty {
		m.Mutex.Lock()
		delete(m.Rooms, room.ID)
		m.Mutex.Unlock()
	} else {
		m.BroadcastLobby(room)
	}
}

func (m *RoomManager) StartGame(room *domain.Room) {
	room.Mutex.Lock()
	defer room.Mutex.Unlock()

	if len(room.Players) < 3 {
		return
	}

	room.State = "IN_GAME"
	room.Hero = Heroes[rand.IntN(len(Heroes))]

	playersList := make([]*domain.Player, 0, len(room.Players))
	for _, p := range room.Players {
		playersList = append(playersList, p)
	}
	spyIndex := rand.IntN(len(playersList))

	for i, p := range playersList {
		if i == spyIndex {
			p.Role = "SPY"
			room.SpyName = p.Name
		} else {
			p.Role = "HERO"
		}

		msg := domain.Message{
			Type: "GAME_STARTED",
			Payload: map[string]string{
				"role": p.Role,
				"hero": room.Hero,
			},
		}
		p.Conn.WriteJSON(msg)
	}
}

func (m *RoomManager) EndGame(room *domain.Room, reason string) {
	room.Mutex.Lock()
	room.State = "LOBBY"
	room.Mutex.Unlock()

	msg := domain.Message{
		Type: "GAME_ENDED",
		Payload: map[string]string{
			"reason": reason,
			"spy":    room.SpyName,
			"hero":   room.Hero,
		},
	}
	for ws := range room.Players {
		ws.WriteJSON(msg)
	}
	m.BroadcastLobby(room)
}

func (m *RoomManager) BroadcastLobby(room *domain.Room) {
	room.Mutex.Lock()
	defer room.Mutex.Unlock()

	var names []string
	for _, p := range room.Players {
		names = append(names, p.Name)
	}

	msg := domain.Message{Type: "LOBBY_UPDATE", Payload: names}
	for ws := range room.Players {
		ws.WriteJSON(msg)
	}
}
