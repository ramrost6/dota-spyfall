package ws

import (
	"dota-spyfall/internal/domain"
	"dota-spyfall/internal/game"
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

type Handler struct {
	manager  *game.RoomManager
	upgrader websocket.Upgrader
}

func NewHandler(manager *game.RoomManager) *Handler {
	return &Handler{
		manager: manager,
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool { return true },
		},
	}
}

func (h *Handler) HandleConnections(w http.ResponseWriter, r *http.Request) {
	ws, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("Ошибка апгрейда соединения:", err)
		return
	}
	defer ws.Close()

	var currentRoom *domain.Room
	// Удаляем var currentPlayer *domain.Player, так как он здесь не нужен

	for {
		var msg domain.Message
		err := ws.ReadJSON(&msg)
		if err != nil {
			if currentRoom != nil {
				h.manager.LeaveRoom(currentRoom, ws)
			}
			break
		}

		switch msg.Type {
		case "JOIN":
			// Используем _, чтобы сказать компилятору: "Я знаю, что функция возвращает второе значение, но мне оно не нужно"
			currentRoom, _ = h.manager.JoinRoom(msg.RoomID, msg.Name, ws)
		case "START":
			if currentRoom != nil {
				h.manager.StartGame(currentRoom)
			}
		case "END_GAME":
			if currentRoom != nil {
				if reason, ok := msg.Payload.(string); ok {
					h.manager.EndGame(currentRoom, reason)
				}
			}
		}
	}
}
