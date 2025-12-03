package main

import (
	"log"
	"net/http"

	"realtime-mempool-monitor/internal/ws"
)

func main() {
	hub := ws.NewHub()

	go hub.Run()

	http.HandleFunc("/ws", hub.HandleConnections)

	log.Println("🌐 WebSocket server running at ws://localhost:8090/ws")

	log.Fatal(http.ListenAndServe(":8090", nil))
}
