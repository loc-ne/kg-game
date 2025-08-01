package websocket

import (
    "fmt"
    "sync"
)

type Client struct {
    ID       int
    SendChan chan Message
}

type Hub struct {
    roomID     string
    clients    map[int]*Client
    eventBus   *EventBus
    broadcast  chan Message
    register   chan *Client
    unregister chan *Client
    mutex      sync.RWMutex
}

func NewHub(roomID string, eventBus *EventBus) *Hub {
    hub := &Hub{
        roomID:     roomID,
        clients:    make(map[int]*Client),
        eventBus:   eventBus,
        broadcast:  make(chan Message),
        register:   make(chan *Client),
        unregister: make(chan *Client),
    }

    hub.eventBus.Subscribe(EventGameUpdate, hub.handleGameUpdate)
    hub.eventBus.Subscribe(EventPlayerStatus, hub.handlePlayerStatus)
    hub.eventBus.Subscribe(EventGameResult, hub.handleGameResult)
    hub.eventBus.Subscribe(EventError, hub.handleError)
    hub.eventBus.Subscribe(EventChat, hub.handleChat)

    return hub
}

func (h *Hub) Run() {
    for {
        select {
        case client := <-h.register:
            h.mutex.Lock()
            h.clients[client.ID] = client
            h.mutex.Unlock()
            fmt.Printf(" Client %d registered in Hub for room %s\n", client.ID, h.roomID)
            // h.eventBus.Publish(Event{
            //     Type:      EventRequestGameState,
            //     RoomID:    h.roomID,
            //     Recipient: client.ID,
            //     Sender:    0,
            // })

        case client := <-h.unregister:
            h.mutex.Lock()
            if _, exists := h.clients[client.ID]; exists {
                close(client.SendChan)
                delete(h.clients, client.ID)
                fmt.Printf(" Client %d unregistered from Hub for room %s\n", client.ID, h.roomID)
                h.eventBus.Publish(Event{
                    Type: EventPlayerStatus,
                    Data: PlayerStatusData{
                        PlayerID: client.ID,
                        Online:   false,
                    },
                    RoomID:    h.roomID,
                    Recipient: 0,
                })
            }
            h.mutex.Unlock()

        case msg := <-h.broadcast:
            h.mutex.RLock()
            if msg.Recipient == 0 {
                for _, client := range h.clients {
                    select {
                    case client.SendChan <- msg:
                    default:
                        fmt.Printf("⚠️ Failed to send message to client %d\n", client.ID)
                    }
                }
            } else {
                if client, exists := h.clients[msg.Recipient]; exists {
                    select {
                    case client.SendChan <- msg:
                    default:
                        fmt.Printf("⚠️ Failed to send message to client %d\n", msg.Recipient)
                    }
                }
            }
            h.mutex.RUnlock()
        }
    }
}

func (h *Hub) RegisterClient(clientID int) *Client {
    client := &Client{
        ID:       clientID,
        SendChan: make(chan Message, 256),
    }
    h.register <- client
    return client
}

func (h *Hub) UnregisterClient(clientID int) {
    h.mutex.RLock()
    client, exists := h.clients[clientID]
    h.mutex.RUnlock()
    if exists {
        h.unregister <- client
    }
}

func (h *Hub) Broadcast(msg Message) {
    h.broadcast <- msg
}

func (h *Hub) handleGameUpdate(event Event) {
    if event.RoomID != h.roomID {
        return
    }
    h.Broadcast(Message{
        Type:      MessageGameUpdate,
        Data:      event.Data,
        Recipient: event.Recipient,
        Sender:    event.Sender,
    })
}

func (h *Hub) handlePlayerStatus(event Event) {
    if event.RoomID != h.roomID {
        return
    }
    h.Broadcast(Message{
        Type:      MessagePlayerStatus,
        Data:      event.Data,
        Recipient: event.Recipient,
        Sender:    event.Sender,
    })
}

func (h *Hub) handleGameResult(event Event) {
    if event.RoomID != h.roomID {
        return
    }
    h.Broadcast(Message{
        Type:      MessageGameResult,
        Data:      event.Data,
        Recipient: event.Recipient,
        Sender:    event.Sender,
    })
}

func (h *Hub) handleError(event Event) {
    if event.RoomID != h.roomID {
        return
    }
    h.Broadcast(Message{
        Type:      MessageError,
        Data:      event.Data,
        Recipient: event.Recipient,
        Sender:    event.Sender,
    })
}

func (h *Hub) handleChat(event Event) {
    if event.RoomID != h.roomID {
        return
    }
    h.Broadcast(Message{
        Type:      MessageChat,
        Data:      event.Data,
        Recipient: event.Recipient,
        Sender:    event.Sender,
    })
}
