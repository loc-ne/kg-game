package service

import (
    "context"
    "github.com/tenban/game-service/internal/model"
    "github.com/tenban/game-service/internal/repository"
)

type GameService struct {
    repo repository.GameRepository
}

func NewGameService(repo repository.GameRepository) *GameService {
    return &GameService{repo: repo}
}

func (s *GameService) GetGameByID(ctx context.Context, gameId string) (model.Game, error) {
    return s.repo.GetByID(ctx, gameId)
}

func (s *GameService) CreateGame(ctx context.Context, game model.Game) error {
    return s.repo.Create(ctx, game)
}
