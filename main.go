package main

import (
	"dota-spyfall/internal/game"
	"dota-spyfall/internal/ws"
	"log"
	"net/http"
)

func main() {
	//rand.Seed(time.Now().UnixNano())

	roomManager := game.NewRoomManager()
	wsHandler := ws.NewHandler(roomManager)

	http.Handle("/", http.FileServer(http.Dir("./public")))
	http.HandleFunc("/ws", wsHandler.HandleConnections)

	log.Fatal(http.ListenAndServe(":8080", nil))
}
