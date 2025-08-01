package websocket

import (
    "fmt"
    "sync"
    "time"
    "strconv"
    "github.com/tenban/game-service/internal/engine"
    "github.com/tenban/game-service/internal/model"

)

type Player struct {
    ID       int `json:"userId"`       
    Username string `json:"username"`
    Color    string `json:"color"`       
    Rating   int    `json:"rating,omitempty"`
    IsGuest  bool   `json:"isGuest"`    
    IsOnline bool   `json:"isOnline"`   
}

type TimeControl struct {
    Type        string `json:"type"`        // "bullet", "blitz", "rapid", "classical"
    InitialTime int    `json:"initialTime"` // initial time
    Increment   int    `json:"increment"`   // Increment per move in seconds
}

type Room struct {
    ID          string                     `json:"id"`
    Name        string                     `json:"name"`
    Players     map[int]*Player         `json:"players"`
    Spectators  map[int]*Player         `json:"spectators"`
    GameState   *engine.ServerGameState    `json:"gameState"`
    
    TimeControl   *TimeControl `json:"timeControl"`
    WhiteTimeLeft int          `json:"whiteTimeLeft"`
    BlackTimeLeft int          `json:"blackTimeLeft"`
    LastMoveTime  time.Time    `json:"lastMoveTime"`
    
    CreatedAt   time.Time                  `json:"createdAt"`
    UpdatedAt   time.Time                  `json:"updatedAt"`
    Hub         *Hub                       `json:"-"`
    mutex       sync.RWMutex               `json:"-"`
    eventBus    *EventBus                   `json:"-"` 
    jobs chan model.Game                    `json:"-"`
}

// Constructor nhận data từ matchmaking service
func CreateRoom(roomID, roomName string, player1Data, player2Data map[string]interface{}, timeControl *TimeControl, colors map[string]string, eventBus *EventBus, jobs chan model.Game) *Room {
    room := &Room{
        ID:         roomID,
        Name:       roomName,
        Players:    make(map[int]*Player),
        Spectators: make(map[int]*Player),
        CreatedAt:  time.Now(),
        UpdatedAt:  time.Now(),
        eventBus:   eventBus,
        jobs: jobs,
    }

    player1 := &Player{
        ID:       player1Data["userId"].(int),
        Username: player1Data["username"].(string),
        Rating:   player1Data["rating"].(int),
        IsGuest:  player1Data["isGuest"].(bool),
        Color:    colors["player1"],
        IsOnline: true,
    }

    player2 := &Player{
        ID:       player2Data["userId"].(int),
        Username: player2Data["username"].(string),
        Rating:   player2Data["rating"].(int),
        IsGuest:  player2Data["isGuest"].(bool),
        Color:    colors["player2"],
        IsOnline: true,
    }

    room.Players[player1.ID] = player1
    room.Players[player2.ID] = player2

    if timeControl != nil {
        room.TimeControl = timeControl
        room.WhiteTimeLeft = timeControl.InitialTime
        room.BlackTimeLeft = timeControl.InitialTime
    }

    room.startGame()

    // Đăng ký xử lý sự kiện
    room.eventBus.Subscribe(EventRequestGameState, room.handleRequestGameState)
    room.eventBus.Subscribe(EventChat, room.handleChat)
    room.eventBus.Subscribe(EventMove, room.handleMove)

    return room
}


func (r *Room) startGame() {
    // Initialize chess engine
    chessEngine := &engine.ChessEngine{}
    
    // Create initial server game state
    r.GameState = chessEngine.CreateServerGameState()
    
    // Game is now ready for moves
    fmt.Printf("Room %s: Game state initialized, waiting for white's first move\n", r.ID)
}

func (r *Room) handleRequestGameState(event Event) {
    if event.RoomID != r.ID {
        return
    }
    // Phản hồi trạng thái ban đầu cho client cụ thể
    r.mutex.RLock()
    defer r.mutex.RUnlock()
    r.eventBus.Publish(Event{
        Type: EventGameUpdate,
        Data: GameUpdateData{
            WhiteTimeLeft: r.WhiteTimeLeft,
            BlackTimeLeft: r.BlackTimeLeft,
            GameState:     r.GameState,
        },
        RoomID:    r.ID,
        Recipient: event.Recipient,
        Sender:    0,
    })
}

func (r *Room) handleMove(event Event) {
    if event.RoomID != r.ID {
        return
    }
    // Xử lý nước đi từ client
    if event.Data != nil {
        data, ok := event.Data.(map[string]interface{})
        if !ok {
            r.eventBus.Publish(Event{
                Type:      EventError,
                Data:      ErrorData{Message: "invalid move data"},
                RoomID:    r.ID,
                Recipient: event.Sender,
            })
            return
        }
        fromRow, _ := data["fromRow"].(float64)
        fromCol, _ := data["fromCol"].(float64)
        toRow, _ := data["toRow"].(float64)
        toCol, _ := data["toCol"].(float64)

        err := r.MakeMove(event.Sender, engine.Position{Row: int(fromRow), Col: int(fromCol)}, engine.Position{Row: int(toRow), Col: int(toCol)})
        if err != nil {
            r.eventBus.Publish(Event{
                Type:      EventError,
                Data:      ErrorData{Message: err.Error()},
                RoomID:    r.ID,
                Recipient: event.Sender,
            })
        }
    }
}

// Make move with comprehensive validation and time management
func (r *Room) MakeMove(playerID int, from, to engine.Position) error {
    r.mutex.Lock()
    defer r.mutex.Unlock()
    
    // 1. Check if spectator trying to move 
    if _, isSpectator := r.Spectators[playerID]; isSpectator {
        return fmt.Errorf("spectators cannot make moves")
    }
    
    // 2. Get and validate player
    player, exists := r.Players[playerID]
    if !exists {
        return fmt.Errorf("player not found in this room")
    }
    
    // 3. Check if player is online
    if !player.IsOnline {
        return fmt.Errorf("player is offline")
    }
    
    // 4. Validate turn
    if player.Color != r.GameState.ActiveColor {
        return fmt.Errorf("not your turn")
    }
    
    // 5. Update time before move (subtract elapsed time)
    r.updatePlayerTime()

    
    // 6. Check if player has time left after update
    if r.GameState.ActiveColor == "white" && r.WhiteTimeLeft <= 0 {
        r.handleTimeOut("white")
        return fmt.Errorf("white time expired")
    }

    if r.GameState.ActiveColor == "black" && r.BlackTimeLeft <= 0 {
        r.handleTimeOut("black")
        return fmt.Errorf("black time expired")
    }
    
    // 8. Validate move positions
    if err := r.validateMovePositions(from, to); err != nil {
        return err
    }

    gameBefore := r.GameState.Bitboards
    stateBefore := engine.GameState{
        ActiveColor:     r.GameState.ActiveColor,
        CastlingRights:  r.GameState.CastlingRights,
        EnPassantSquare: r.GameState.EnPassantSquare,
        MoveCount:       r.GameState.FullMoveNumber,
        HalfMoveClock:   r.GameState.HalfMoveClock,
    }
    
    // 9. Execute move using chess engine
    chessEngine := &engine.ChessEngine{}
    success := chessEngine.ExecuteServerMove(r.GameState, from, to)
    if !success {
        return fmt.Errorf("invalid move: from (%d,%d) to (%d,%d)", from.Row, from.Col, to.Row, to.Col)
    }

    notation := chessEngine.BuildNotation(
    gameBefore,
    stateBefore,
    r.GameState.Bitboards,
    engine.GameState{
        ActiveColor:     r.GameState.ActiveColor,
        CastlingRights:  r.GameState.CastlingRights,
        EnPassantSquare: r.GameState.EnPassantSquare,
        MoveCount:       r.GameState.FullMoveNumber,
        HalfMoveClock:   r.GameState.HalfMoveClock,
    },
    from, to,
    )
    r.addNotationToMoveHistory(notation)

    // 10. Post-move actions
    r.addTimeIncrement()        // Add increment for the player who just moved
    r.LastMoveTime = time.Now() // Update move time for next player
    r.UpdatedAt = time.Now()    // Update room timestamp
    
    // 11. Check if game ended after this move
    r.eventBus.Publish(Event{
        Type: EventGameUpdate,
        Data: GameUpdateData{
            WhiteTimeLeft: r.WhiteTimeLeft,
            BlackTimeLeft: r.BlackTimeLeft,
            GameState: r.GameState,
        },
        RoomID:    r.ID,
        Recipient: 0,
    })

    r.switchTurn()

    finished, winner, reason := r.isGameFinished()
    if finished {
        r.endGame(winner, reason)
    }


    r.logMove(player, from, to)
    
    return nil
}

func (r *Room) switchTurn() {
    if r.GameState.ActiveColor == "white" {
        r.GameState.ActiveColor = "black"
    } else {
        r.GameState.ActiveColor = "white"
    }
}

func (r *Room) addNotationToMoveHistory(notation string) {
    // Xác định lượt đi (trắng hay đen)
    isWhite := r.GameState.ActiveColor == "white" // vì vừa switchTurn xong
    if isWhite {
        // Nếu là lượt trắng, tạo mới moveNotation
        moveNum := len(r.GameState.MoveHistory) + 1
        r.GameState.MoveHistory = append(r.GameState.MoveHistory, engine.MoveNotation{
            MoveNumber: moveNum,
            White:      notation,
            Black:      "",
        })
    } else {
        // Nếu là lượt đen, cập nhật nước đi đen cho lượt cuối cùng
        if len(r.GameState.MoveHistory) == 0 {
            r.GameState.MoveHistory = append(r.GameState.MoveHistory, engine.MoveNotation{
                MoveNumber: 1,
                White:      "",
                Black:      notation,
            })
        } else {
            r.GameState.MoveHistory[len(r.GameState.MoveHistory)-1].Black = notation
        }
    }
}

// Validate move positions
func (r *Room) validateMovePositions(from, to engine.Position) error {
    // Check if positions are within board bounds (0-7)
    if from.Row < 0 || from.Row > 7 || from.Col < 0 || from.Col > 7 {
        return fmt.Errorf("invalid 'from' position: row and col must be 0-7")
    }
    if to.Row < 0 || to.Row > 7 || to.Col < 0 || to.Col > 7 {
        return fmt.Errorf("invalid 'to' position: row and col must be 0-7")
    }
    // Check if trying to move to same position
    if from.Row == to.Row && from.Col == to.Col {
        return fmt.Errorf("cannot move piece to the same position")
    }
    return nil
}

// Update current player's remaining time
func (r *Room) updatePlayerTime() {
    if r.LastMoveTime.IsZero() || r.GameState == nil {
        return
    }
    
    elapsed := int(time.Since(r.LastMoveTime).Seconds())
    
    if r.GameState.ActiveColor == "white" {
        r.WhiteTimeLeft -= elapsed
        if r.WhiteTimeLeft < 0 {
            r.WhiteTimeLeft = 0
        }
    } else {
        r.BlackTimeLeft -= elapsed
        if r.BlackTimeLeft < 0 {
            r.BlackTimeLeft = 0
        }
    }
}

// Add time increment after successful move
func (r *Room) addTimeIncrement() {
    if r.TimeControl == nil || r.TimeControl.Increment == 0 {
        return
    }
    
    // Add increment to the player who just moved
    if r.GameState.ActiveColor == "white" {
        r.WhiteTimeLeft += r.TimeControl.Increment
    } else {
        r.BlackTimeLeft += r.TimeControl.Increment
    }
}

// Handle time out
func (r *Room) handleTimeOut(color string) {
    winner := "black"
    if color == "black" {
        winner = "white"
    }
    reason := "timeout"
    r.eventBus.Publish(Event{
            Type: EventGameResult,
            Data: GameResultData{
                Result: winner + " win",
                Reason: reason,
            },
            RoomID:    r.ID,
            Recipient: 0,
        })
    r.endGame(winner, reason)
    
}

// Check if game is finished
func (r *Room) isGameFinished() (bool, string, string) {
    if r.GameState == nil {
        return false, "", ""
    }
    chessEngine := &engine.ChessEngine{}
    finished, reason := chessEngine.IsGameOver(
        r.GameState.Bitboards,
        engine.GameState{
            ActiveColor:     r.GameState.ActiveColor,
            CastlingRights:  r.GameState.CastlingRights,
            EnPassantSquare: r.GameState.EnPassantSquare,
            MoveCount:       r.GameState.FullMoveNumber,
            HalfMoveClock:   r.GameState.HalfMoveClock,
        },
        r.GameState.PositionCounts,
        r.GameState.CurrentFen,
    )

    winner := "black"
    if finished {
        drawReasons := map[string]bool{
        "threefold repetition":   true,
        "stalemate":              true,
        "insufficient material":  true,
        "fifty move rule":        true,
        }

        if drawReasons[reason] {
            winner = "none"
        } else if r.GameState.ActiveColor == "black" {
            winner = "white"
        }

        r.eventBus.Publish(Event{
            Type: EventGameResult,
            Data: GameResultData{
                Result: winner + " win",
                Reason: reason,
            },
            RoomID:    r.ID,
            Recipient: 0,
        })
    }
    return finished, winner, reason
}

// End game (internal method)
func (r *Room) endGame(winner string, reason string) {
    whitePlayer := r.getPlayerByColor("white")
    blackPlayer := r.getPlayerByColor("black")
    result := "draw"
    winnerId := "none"
    if winner == "white" {
        result = "1:0"
        winnerId = strconv.Itoa(whitePlayer.ID)
    } else {
        result = "0:1"
        winnerId = strconv.Itoa(blackPlayer.ID)
    }

    chessEngine := &engine.ChessEngine{}
    castlingStr := r.GameState.CastlingRights.ToFEN()
    enPassantStr := r.GameState.EnPassantSquare.ToFEN()
    
    game := model.Game{
        GameID: r.ID,
        Players: struct {
            White model.PlayerInfo `bson:"white"`
            Black model.PlayerInfo `bson:"black"`
        }{
            White: model.PlayerInfo{
                UserID:   whitePlayer.ID,
                Username: whitePlayer.Username,
                Elo:      whitePlayer.Rating,
            },
            Black: model.PlayerInfo{
                UserID:   blackPlayer.ID,
                Username: blackPlayer.Username,
                Elo:      blackPlayer.Rating,
            },
        },
        Moves:       moveHistoryToNotationList(r.GameState.MoveHistory), 
        Result:      result,                   
        CreatedAt:   r.CreatedAt,
        TimeControl: strconv.Itoa(r.TimeControl.InitialTime/60) + "+" + strconv.Itoa(r.TimeControl.Increment),
        GameType:    r.TimeControl.Type, 
        WinnerID:    winnerId, 
        WhiteTimeLeft: r.WhiteTimeLeft,
        BlackTimeLeft: r.BlackTimeLeft,
        Reason: reason,
        LastFen: chessEngine.BitboardToFEN(
            r.GameState.Bitboards,
            r.GameState.ActiveColor,
            castlingStr,
            enPassantStr,
            r.GameState.HalfMoveClock,
            r.GameState.FullMoveNumber,
        ),
    }

    r.jobs <- game 

    r.eventBus.Publish(Event{
        Type: EventRoomEnd,
        RoomID: r.ID,
        Data: nil,
        Recipient: 0,
    })
}

// Log move for debugging/analytics
func (r *Room) logMove(player *Player, from, to engine.Position) {
    fmt.Printf("♟️  Move in room %s: %s (%s) moved from %s%d to %s%d\n",
        r.ID,
        player.Username,
        player.Color,
        string(rune('a'+from.Col)), from.Row+1,
        string(rune('a'+to.Col)), to.Row+1,
    )
}

func moveHistoryToNotationList(history []engine.MoveNotation) []string {
    var moves []string
    for _, m := range history {
        if m.White != "" {
            moves = append(moves, m.White)
        }
        if m.Black != "" {
            moves = append(moves, m.Black)
        }
    }
    return moves
}

// Get player by color
func (r *Room) getPlayerByColor(color string) *Player {
    for _, player := range r.Players {
        if player.Color == color {
            return player
        }
    }
    return nil
}


// Set player online/offline status
func (r *Room) SetPlayerOnline(playerID int, online bool) error {
    r.mutex.Lock()
    defer r.mutex.Unlock()

    player, exists := r.Players[playerID]
    if !exists {
        return fmt.Errorf("player not found")
    }

    player.IsOnline = online
    r.UpdatedAt = time.Now()

    r.eventBus.Publish(Event{
        Type: EventPlayerStatus,
        Data: PlayerStatusData{
            PlayerID: playerID,
            Online:   online,
        },
        RoomID:    r.ID,
        Recipient: 0,
    })

    if !online {
        fmt.Printf(" Player %s disconnected from room %s\n", player.Username, r.ID)
    } else {
        fmt.Printf(" Player %s reconnected to room %s\n", player.Username, r.ID)
    }

    return nil
} 

func (r *Room) handleChat(event Event) {
    if event.RoomID != r.ID {
        return
    }
    if data, ok := event.Data.(map[string]interface{}); ok {
        message, _ := data["message"].(string)
        username, _ := data["username"].(string)
        r.eventBus.Publish(Event{
            Type: EventChat,
            Data: ChatData{
                Message:  message,
                Username: username,
            },
            RoomID:    r.ID,
            Recipient: 0,
            Sender:    event.Sender,
        })
    }
}
