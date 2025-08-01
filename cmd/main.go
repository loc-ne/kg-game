package main

import (
    "fmt"
    "strconv"
    "net/http"
    "github.com/gin-gonic/gin"
    "github.com/tenban/game-service/internal/handler/websocket"
    httpHandler "github.com/tenban/game-service/internal/handler/http"
    "github.com/gin-contrib/cors"
    "go.mongodb.org/mongo-driver/v2/mongo"
    "go.mongodb.org/mongo-driver/v2/mongo/options"
    "go.mongodb.org/mongo-driver/v2/mongo/readpref"
    "context"
    "github.com/tenban/game-service/internal/model"
    "github.com/tenban/game-service/internal/repository"
    "github.com/tenban/game-service/internal/service"
    "sync"
)

func main() {
    roomManager := websocket.NewRoomManager()
    wsManager := websocket.NewWebSocketManager(roomManager)
    router := gin.Default()

    router.Use(cors.New(cors.Config{
        AllowOrigins:     []string{"https://kg-frontend-gamma.vercel.app/"},
        AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
        AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
        ExposeHeaders:    []string{"Content-Length"},
        AllowCredentials: true,
    }))

    // WebSocket endpoint
    router.GET("/ws", func(c *gin.Context) {
        roomID := c.Query("roomID")
        clientID, err := strconv.Atoi(c.Query("clientID"))
        if err != nil {
            c.String(http.StatusBadRequest, "Invalid clientID")
            return
        }
        err = wsManager.HandleWebSocket(c.Writer, c.Request, roomID, clientID)
        if err != nil {
            c.String(http.StatusInternalServerError, err.Error())
            return
        }
    })

    serverAPI := options.ServerAPI(options.ServerAPIVersion1)
    opts := options.Client().ApplyURI("mongodb+srv://nakrothnguyen127:zkpHsO8fNFuuS1kZ@cluster0.fqgz7hu.mongodb.net/?retryWrites=true&w=majority&appName=Cluster0").SetServerAPIOptions(serverAPI)
    // Create a new client and connect to the server
    client, err := mongo.Connect(opts)
    if err != nil {
        panic(err)
    }
    defer func() {
        if err = client.Disconnect(context.TODO()); err != nil {
        panic(err)
        }
    }()
    // Send a ping to confirm a successful connection
    if err := client.Ping(context.TODO(), readpref.Primary()); err != nil {
        panic(err)
    }
    fmt.Println("Pinged your deployment. You successfully connected to MongoDB!")

    db := client.Database("kangyoo")
    gameRepo := repository.NewMongoGameRepo(db)
    gameService := service.NewGameService(gameRepo)

    jobs := make(chan model.Game, 100)

    var wg sync.WaitGroup
    numWorkers := 4
    go service.StartSaveGameWorkerPool(jobs, &wg, numWorkers, gameService)

    // Đăng ký API game routes
    httpHandler.RegisterGameRoutes(router, roomManager, jobs, gameService)

    fmt.Println("Server started on :3003")
    if runErr := router.Run(":3003"); runErr != nil {
    panic("ListenAndServe: " + runErr.Error())
    }

}