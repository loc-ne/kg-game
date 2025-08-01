package websocket

import (
    "fmt"
    "net/http"
    "github.com/gorilla/websocket"
)

type WebSocketManager struct {
    roomManager *RoomManager
    upgrader    websocket.Upgrader
}

func NewWebSocketManager(roomManager *RoomManager) *WebSocketManager {
    return &WebSocketManager{
        roomManager: roomManager,
        upgrader: websocket.Upgrader{
            ReadBufferSize:  1024,
            WriteBufferSize: 1024,
            CheckOrigin: func(r *http.Request) bool { return true },
        },
    }
}

func (wm *WebSocketManager) HandleWebSocket(w http.ResponseWriter, r *http.Request, roomID string, clientID int) error {
    conn, err := wm.upgrader.Upgrade(w, r, nil)
    if err != nil {
        fmt.Printf("Failed to upgrade WebSocket: %v\n", err)
        return err
    }
    fmt.Printf("WebSocket request: roomID=%s, clientID=%d\n", roomID, clientID)
    hub := wm.roomManager.GetHub(roomID)
    if hub == nil {
        conn.Close()
        return fmt.Errorf("room %s not found", roomID)
    }

    client := hub.RegisterClient(clientID)
    go wm.writeMessages(client, conn)
    go wm.readMessages(client, hub, conn)
    return nil
}

func (wm *WebSocketManager) writeMessages(client *Client, conn *websocket.Conn) {
    defer conn.Close()
    for msg := range client.SendChan {
        err := conn.WriteJSON(msg)
        if err != nil {
            fmt.Printf("Error writing to WebSocket for client %d: %v\n", client.ID, err)
            wm.roomManager.GetHub(conn.RemoteAddr().String()).UnregisterClient(client.ID)
            return
        }
    }
}

func (wm *WebSocketManager) readMessages(client *Client, hub *Hub, conn *websocket.Conn) {
    defer conn.Close()
    for {
        var msg Message
        err := conn.ReadJSON(&msg)
        if err != nil {
            fmt.Printf(" Error reading from WebSocket for client %d: %v\n", client.ID, err)
            hub.UnregisterClient(client.ID)
            return
        }

        eventType := EventType(msg.Type)
        if msg.Type == "move" { 
            eventType = EventMove
        }
        hub.eventBus.Publish(Event{
            Type:      eventType,
            Data:      msg.Data,
            RoomID:    hub.roomID,
            Recipient: msg.Recipient,
            Sender:    client.ID,
        })

    }
}
