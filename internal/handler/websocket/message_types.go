package websocket

import "github.com/tenban/game-service/internal/engine"
// MessageType định nghĩa các loại thông điệp
type MessageType string

const (
    MessageGameUpdate   MessageType = "game_update"   // Cập nhật trạng thái trò chơi (nước đi, thời gian)
    MessagePlayerStatus MessageType = "player_status" // Trạng thái online/offline
    MessageGameResult   MessageType = "game_result"   // Kết quả trò chơi (thắng, thua, hòa)
    MessageError        MessageType = "error" 
    MessageChat MessageType = "chat"        // Thông báo lỗi
)

// GameUpdateData chứa dữ liệu cho thông điệp game_update
type GameUpdateData struct {
    WhiteTimeLeft int                       `json:"whiteTimeLeft"`
    BlackTimeLeft int                       `json:"blackTimeLeft"`
    GameState     *engine.ServerGameState   `json:"gameState"`
}

// MoveData chứa thông tin về một nước đi
type MoveData struct {
    FromRow int `json:"fromRow"`
    FromCol int `json:"fromCol"`
    ToRow   int `json:"toRow"`
    ToCol   int `json:"toCol"`
}

type ChatData struct {
    Message  string `json:"message"`
    Username string `json:"username"`
}
// PlayerStatusData chứa dữ liệu cho thông điệp player_status
type PlayerStatusData struct {
    PlayerID int  `json:"playerID"`
    Online   bool `json:"online"`
}

// GameResultData chứa dữ liệu cho thông điệp game_result
type GameResultData struct {
    Result   string `json:"result"` 
    Reason   string `json:"reason"` // "checkmate", "timeout", "resign", "draw"
}

// ErrorData chứa dữ liệu cho thông điệp error
type ErrorData struct {
    Message string `json:"message"`
}

// Message là cấu trúc thông điệp tổng quát
type Message struct {
    Type      MessageType         `json:"type"`
    Data      interface{}         `json:"data"`
    Recipient int                 `json:"recipient"` // 0 = broadcast, khác 0 = gửi tới client cụ thể
    Sender    int                 `json:"sender"`
}

