package repository

import (
    "context"
    "github.com/tenban/game-service/internal/model"
)

type GameRepository interface {
    GetByID(ctx context.Context, id string) (model.Game, error)
    GetAll(ctx context.Context) ([]model.Game, error)
    Create(ctx context.Context, game model.Game) error
    Update(ctx context.Context, game model.Game) error
    Delete(ctx context.Context, id string) error
}