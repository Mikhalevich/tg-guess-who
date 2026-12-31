package gamesvc

import (
	"context"
	"fmt"
	"uuid"

	"github.com/Mikhalevich/tg-guess-who/internal/domain/model/game"
	"github.com/Mikhalevich/tg-guess-who/internal/domain/model/msginfo"
	"github.com/Mikhalevich/tg-guess-who/internal/domain/model/perror"
	"github.com/Mikhalevich/tg-guess-who/internal/domain/model/promt"
)

func (s *Service) Start(
	ctx context.Context,
	chatID msginfo.ChatID,
) error {
	if s.isGameAlreadyExists(ctx, chatID) {
		//nolint:wrapcheck
		return perror.AlreadyExists("game already started")
	}

	var (
		llmPromt promt.Promt
		msgs     = []string{llmPromt.StartGame("")}
	)

	rawContent, err := s.llm.Content(
		ctx,
		llmPromt.Promt(),
		msgs,
	)

	if err != nil {
		return fmt.Errorf("llm content: %w", err)
	}

	rsp, err := llmPromt.ParseResponse(rawContent)
	if err != nil {
		return fmt.Errorf("game started response: %w", err)
	}

	if rsp.Status != promt.StatusStart {
		return fmt.Errorf("invalid respose for start game: %q", rsp.Status.String())
	}

	newGame := game.Game{
		ID:       game.IDFromString(uuid.NewV7().String()),
		ChatID:   chatID,
		Status:   game.StatusInProgress,
		Secret:   toString(rsp.Secret),
		Category: toString(rsp.Category),
	}

	if err := s.transator.Transaction(ctx, func(ctx context.Context) error {
		if err := s.repository.CreateGame(ctx, newGame); err != nil {
			return fmt.Errorf("create game: %w", err)
		}

		msgs = append(msgs, rawContent)

		if err := s.repository.AddMessages(ctx, newGame.ID, msgs); err != nil {
			return fmt.Errorf("add game messages: %w", err)
		}

		return nil
	}); err != nil {
		return fmt.Errorf("transaction: %w", err)
	}

	return nil
}

func (s *Service) isGameAlreadyExists(ctx context.Context, chatID msginfo.ChatID) bool {
	_, err := s.repository.GetActiveGameByChatID(ctx, chatID)
	if err != nil && perror.IsType(err, perror.TypeNotFound) {
		return false
	}

	return true
}
