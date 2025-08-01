package websocket

import (
    "sync"
)

type EventType string

const (
    EventRequestGameState EventType = "request_game_state" // Yêu cầu trạng thái ban đầu
    EventGameUpdate       EventType = "game_update"        // Cập nhật trạng thái trò chơi
    EventMove             EventType = "move"
    EventChat             EventType = "chat"
    EventPlayerStatus     EventType = "player_status"
    EventGameResult       EventType = "game_result"
    EventError            EventType = "error"
    EventRoomEnd EventType = "room_end"
)

type Event struct {
    Type      EventType
    Data      interface{}
    RoomID    string
    Recipient int
    Sender    int
}

type EventHandler func(event Event)

type EventBus struct {
    subscribers map[EventType][]EventHandler
    mutex       sync.RWMutex
}

func NewEventBus() *EventBus {
    return &EventBus{
        subscribers: make(map[EventType][]EventHandler),
    }
}

func (eb *EventBus) Subscribe(eventType EventType, handler EventHandler) {
    eb.mutex.Lock()
    defer eb.mutex.Unlock()
    eb.subscribers[eventType] = append(eb.subscribers[eventType], handler)
}

func (eb *EventBus) Unsubscribe(eventType EventType, handler EventHandler) {
    eb.mutex.Lock()
    defer eb.mutex.Unlock()
    handlers := eb.subscribers[eventType]
    for i, h := range handlers {
        if &h == &handler {
            eb.subscribers[eventType] = append(handlers[:i], handlers[i+1:]...)
            break
        }
    }
}

func (eb *EventBus) Publish(event Event) {
    eb.mutex.RLock()
    defer eb.mutex.RUnlock()
    if handlers, exists := eb.subscribers[event.Type]; exists {
        for _, handler := range handlers {
            go handler(event)
        }
    }
}
