package gamesvc

import (
	"context"

	"github.com/Mikhalevich/tg-guess-who/internal/domain/model/game"
	"github.com/Mikhalevich/tg-guess-who/internal/domain/model/msginfo"
)

type Repository interface {
	CreateGame(ctx context.Context, gm game.Game) error
	CompleteGame(ctx context.Context, gameID game.ID, status game.Status) error
	GetActiveGameByChatID(ctx context.Context, chatID msginfo.ChatID) (game.Game, error)

	AddGameMessages(ctx context.Context, gameID game.ID, msgs []string) error
	GetGameMessages(ctx context.Context, gameID game.ID) ([]string, error)
}

type LLM interface {
	Content(ctx context.Context, systemPromt string, msgs []string) (string, error)
}

type Service struct {
	repository Repository
	llm        LLM
}

func New(
	repository Repository,
	llm LLM,
) *Service {
	return &Service{
		repository: repository,
		llm:        llm,
	}
}
