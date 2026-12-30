package question

import (
	"context"
	"fmt"

	"github.com/Mikhalevich/tg-guess-who/internal/domain/model/game"
	"github.com/Mikhalevich/tg-guess-who/internal/domain/model/msginfo"
	"github.com/Mikhalevich/tg-guess-who/internal/domain/service/gamesvc"
)

type GameService interface {
	Question(
		ctx context.Context,
		chatID msginfo.ChatID,
		question string,
	) (*gamesvc.QuestionResponse, error)
}

type NofificationService interface {
	QuestionReply(
		ctx context.Context,
		chatID msginfo.ChatID,
		description string,
		clarification string,
	) error

	CompleteGame(
		ctx context.Context,
		chatID msginfo.ChatID,
		secret string,
		category string,
		description string,
		accuracy int,
		accuracyDescription string,
		creativity int,
		creatitivityDescription string,
	) error
}

type Usecase struct {
	gameService         GameService
	notificationService NofificationService
}

func New(
	gameService GameService,
	notificationService NofificationService,
) *Usecase {
	return &Usecase{
		gameService:         gameService,
		notificationService: notificationService,
	}
}

func (u *Usecase) Question(
	ctx context.Context,
	chatID msginfo.ChatID,
	question string,
) error {
	reply, err := u.gameService.Question(ctx, chatID, question)
	if err != nil {
		return fmt.Errorf("qustion: %w", err)
	}

	switch reply.GameStatus {
	case game.StatusInProgress:
		if err := u.notificationService.QuestionReply(
			ctx,
			chatID,
			reply.Description,
			reply.Clarification,
		); err != nil {
			return fmt.Errorf("question reply: %w", err)
		}

	case game.StatusCompleted:
		if err := u.notificationService.CompleteGame(
			ctx,
			chatID,
			reply.Secret,
			reply.Category,
			reply.Description,
			reply.Accuracy,
			reply.AccuracyDescription,
			reply.Creativity,
			reply.CreativityDescription,
		); err != nil {
			return fmt.Errorf("complete game: %w", err)
		}

	default:
		return fmt.Errorf("invalid status: %v", reply.GameStatus)
	}

	return nil
}
