package websocket

import (
    "fmt"
    "sync"
)

type RoomManager struct {
    rooms    map[string]*Room
    hubs     map[string]*Hub
    EventBus *EventBus
    mutex    sync.RWMutex
}

func NewRoomManager() *RoomManager {
    roomManager := &RoomManager{
        rooms:    make(map[string]*Room),
        hubs:     make(map[string]*Hub),
        EventBus: NewEventBus(),
    }
    roomManager.EventBus.Subscribe(EventRoomEnd, func(event Event) {
        fmt.Printf("Room %s ended, removing from RoomManager\n", event.RoomID)
        roomManager.RemoveRoom(event.RoomID)
    })
    return roomManager
}

func (rm *RoomManager) AddRoom(room *Room) {
    rm.mutex.Lock()
    defer rm.mutex.Unlock()
    rm.rooms[room.ID] = room
    hub := NewHub(room.ID, rm.EventBus)
    rm.hubs[room.ID] = hub
    go hub.Run()
    fmt.Printf("Room %s and Hub added to manager\n", room.ID)
}

func (rm *RoomManager) GetRoom(roomID string) *Room {
    rm.mutex.RLock()
    defer rm.mutex.RUnlock()
    return rm.rooms[roomID]
}

func (rm *RoomManager) GetHub(roomID string) *Hub {
    rm.mutex.RLock()
    defer rm.mutex.RUnlock()
    return rm.hubs[roomID]
}

func (rm *RoomManager) RemoveRoom(roomID string) {
    rm.mutex.Lock()
    defer rm.mutex.Unlock()
    delete(rm.rooms, roomID)
    delete(rm.hubs, roomID)
    fmt.Printf("Room %s and Hub removed from manager\n", roomID)
}

func (rm *RoomManager) GetActiveRoomsCount() int {
    rm.mutex.RLock()
    defer rm.mutex.RUnlock()
    return len(rm.rooms)
}
