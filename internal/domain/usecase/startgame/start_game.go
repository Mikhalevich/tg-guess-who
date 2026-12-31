package startgame

import (
	"context"
	"fmt"

	"github.com/Mikhalevich/tg-guess-who/internal/domain/model/msginfo"
)

type GameService interface {
	Start(ctx context.Context, chatID msginfo.ChatID) error
}

type NotificationService interface {
	StartGame(ctx context.Context, chatID msginfo.ChatID) error
}

type Usecase struct {
	gameService         GameService
	notificationService NotificationService
}

func New(
	gameService GameService,
	notificationService NotificationService,
) *Usecase {
	return &Usecase{
		gameService:         gameService,
		notificationService: notificationService,
	}
}

func (u *Usecase) StartGame(
	ctx context.Context,
	chatID msginfo.ChatID,
) error {
	if err := u.gameService.Start(ctx, chatID); err != nil {
		return fmt.Errorf("game service start: %w", err)
	}

	if err := u.notificationService.StartGame(ctx, chatID); err != nil {
		return fmt.Errorf("start game notification: %w", err)
	}

	return nil
}
