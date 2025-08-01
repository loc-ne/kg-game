package http

import (
    "net/http"
    "github.com/gin-gonic/gin"
    "github.com/tenban/game-service/internal/handler/websocket"
    "github.com/google/uuid"
    "github.com/tenban/game-service/internal/service"
    "github.com/tenban/game-service/internal/model"
    "fmt"
)

type CreateRoomRequest struct {
    Player1 struct {
        UserID   int `json:"userId"`
        Username string `json:"username"`
        Rating   int    `json:"rating"`
        IsGuest  bool   `json:"isGuest"`
    } `json:"player1"`
    Player2 struct {
        UserID   int `json:"userId"`
        Username string `json:"username"`
        Rating   int    `json:"rating"`
        IsGuest  bool   `json:"isGuest"`
    } `json:"player2"`
    TimeControl struct {
        Type        string `json:"type"`
        InitialTime int    `json:"initialTime"`
        Increment   int    `json:"increment"`
    } `json:"timeControl"`
    Colors map[string]string `json:"colors"` 
}

func CreateRoomHandler(roomManager *websocket.RoomManager, jobs chan model.Game) gin.HandlerFunc {
    return func(c *gin.Context) {
        var req CreateRoomRequest
        if err := c.ShouldBindJSON(&req); err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
            return
        }

        player1Data := map[string]interface{}{
            "userId":   req.Player1.UserID,
            "username": req.Player1.Username,
            "rating":   req.Player1.Rating,
            "isGuest":  req.Player1.IsGuest,
        }
        player2Data := map[string]interface{}{
            "userId":   req.Player2.UserID,
            "username": req.Player2.Username,
            "rating":   req.Player2.Rating,
            "isGuest":  req.Player2.IsGuest,
        }
        timeControl := &websocket.TimeControl{
            Type:        req.TimeControl.Type,
            InitialTime: req.TimeControl.InitialTime,
            Increment:   req.TimeControl.Increment,
        }
        roomID := uuid.New().String()
        roomName := req.Player1.Username + " vs " + req.Player2.Username

        room := websocket.CreateRoom(
        roomID,
        roomName,
        player1Data,
        player2Data,
        timeControl,
        req.Colors,
        roomManager.EventBus,
        jobs,
        )
        roomManager.AddRoom(room)
    
        c.JSON(http.StatusOK, gin.H{
    		"url": "/game/" + room.ID,
    		"gameId": room.ID,
		})
    }
}

func GetGameInfo(roomManager *websocket.RoomManager) gin.HandlerFunc {
    return func(c *gin.Context) {
        gameId := c.Param("gameId")
        room := roomManager.GetRoom(gameId)
        if room == nil {
            c.JSON(http.StatusNotFound, gin.H{"error": "Room not found"})
            return
        }

        // Chỉ trả về thông tin cần thiết cho UI
        players := make([]gin.H, 0, len(room.Players))
        for _, p := range room.Players {
            players = append(players, gin.H{
                "username": p.Username,
                "userId":   p.ID,
                "rating":   p.Rating,
                "role":     "player",
                "color": p.Color,
            })
        }

        c.JSON(http.StatusOK, gin.H{
            "players":      players,
            "timeControl":  room.TimeControl,
            "gameState":    room.GameState,
            "whiteTimeLeft": room.WhiteTimeLeft,
            "blackTimeLeft": room.BlackTimeLeft,
        })
    }
}

func GetGameFromDB(gameService *service.GameService ) gin.HandlerFunc {
    return func(c *gin.Context) {
        gameId := c.Param("gameId")
        fmt.Print("dumem: ", gameId)
        game, err := gameService.GetGameByID(c.Request.Context(), gameId)
        if err != nil {
            c.JSON(http.StatusNotFound, gin.H{"error": "Game not found"})
            return
        }
        c.JSON(http.StatusOK, game)
    }
}

func RegisterGameRoutes(router *gin.Engine, roomManager *websocket.RoomManager, jobs chan model.Game, gameService *service.GameService ) {
    api := router.Group("/api/v1/games")
    {
        api.POST("", CreateRoomHandler(roomManager, jobs))
        api.GET("/live/:gameId", GetGameInfo(roomManager))
        api.GET("/db/:gameId", GetGameFromDB(gameService))
    }
}