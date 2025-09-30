package main

import (
	"log"
	"net/http"
)

func main() {
	hubManager := newHubManager()

	// The HTTP handler now needs to handle any path starting with /ws/
	http.HandleFunc("/ws/", func(w http.ResponseWriter, r *http.Request) {
		serveWs(hubManager, w, r)
	})

	log.Println("HTTP server started on :8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal("ListenAndServe: ", err)
	}
}
