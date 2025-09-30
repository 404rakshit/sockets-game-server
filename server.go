package main

import (
	"log"
	"net/http"
	"strings"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all connections
	},
}

// serveWs handles websocket requests from the peer.
func serveWs(hubManager *HubManager, w http.ResponseWriter, r *http.Request) {
	// Extract room name from the URL path. e.g., "/ws/my-room" -> "my-room"
	roomName := strings.TrimPrefix(r.URL.Path, "/ws/")
	if roomName == "" {
		http.Error(w, "Room name is required", http.StatusBadRequest)
		return
	}

	hub := hubManager.getOrCreateHub(roomName)

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println(err)
		return
	}

	client := &Client{hub: hub, conn: conn, send: make(chan []byte, 256)}
	client.hub.register <- client

	go client.writePump()
	go client.readPump()
}
