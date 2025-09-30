package main

import (
	"log"
	"sync"
)

// HubManager manages all the active hubs (chat rooms).
type HubManager struct {
	hubs      map[string]*Hub
	hubsMutex sync.RWMutex
}

func newHubManager() *HubManager {
	return &HubManager{
		hubs: make(map[string]*Hub),
	}
}

// getOrCreateHub finds a hub for a given room name, or creates it if it doesn't exist.
func (hm *HubManager) getOrCreateHub(roomName string) *Hub {
	hm.hubsMutex.RLock()
	hub, ok := hm.hubs[roomName]
	hm.hubsMutex.RUnlock()

	if !ok {
		hm.hubsMutex.Lock()
		// Double-check if another goroutine created the hub while we were waiting for the lock.
		hub, ok = hm.hubs[roomName]
		if !ok {
			hub = newHub()
			go hub.run()
			hm.hubs[roomName] = hub
			log.Printf("Created a new hub for room: %s", roomName)
		}
		hm.hubsMutex.Unlock()
	}
	return hub
}
