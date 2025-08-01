package service

import (
    "fmt"
    "sync"
    "context"
	"github.com/tenban/game-service/internal/model"
)

type GameData = model.Game 

func StartSaveGameWorkerPool(jobs <-chan GameData, wg *sync.WaitGroup, numWorkers int, gameService *GameService) {
    for i := 0; i < numWorkers; i++ {
        go func(workerID int) {
            for job := range jobs {
                err := gameService.CreateGame(context.Background(), job)
                if err != nil {
                    fmt.Printf("[Worker %d] Failed to save game ID %s: %v\n", workerID, job.ID, err)
                }
            }
        }(i)
    }
}