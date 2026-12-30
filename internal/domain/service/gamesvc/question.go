package gamesvc

import (
	"context"
	"fmt"

	"github.com/Mikhalevich/tg-guess-who/internal/domain/model/game"
	"github.com/Mikhalevich/tg-guess-who/internal/domain/model/msginfo"
	"github.com/Mikhalevich/tg-guess-who/internal/domain/model/promt"
	"github.com/Mikhalevich/tg-guess-who/internal/infra/logger"
)

type QuestionResponse struct {
	GameStatus            game.Status
	Description           string
	Accuracy              int
	AccuracyDescription   string
	Creativity            int
	CreativityDescription string
}

func (s *Service) Question(
	ctx context.Context,
	chatID msginfo.ChatID,
	question string,
) (*QuestionResponse, error) {
	var (
		llmPromt promt.Promt
	)

	currGame, err := s.repository.GetActiveGameByChatID(ctx, chatID)
	if err != nil {
		return nil, fmt.Errorf("get active game by chat_id: %w", err)
	}

	msgs, err := s.repository.GetGameMessages(ctx, currGame.ID)
	if err != nil {
		return nil, fmt.Errorf("get game messages: %w", err)
	}

	msgs = append(msgs, question)

	rawContent, err := s.llm.Content(
		ctx,
		llmPromt.Promt(),
		msgs,
	)

	logger.FromContext(ctx).
		WithField("raw_content", rawContent).
		Info("llm raw content")

	rsp, err := llmPromt.ParseResponse(rawContent)
	if err != nil {
		return nil, fmt.Errorf("parse llm response: %w", err)
	}

	if err := s.repository.AddGameMessages(
		ctx,
		currGame.ID,
		[]string{question, rawContent},
	); err != nil {
		return nil, fmt.Errorf("add game messages: %w", err)
	}

	switch rsp.Status {
	case promt.StatusInProgress:
		return &QuestionResponse{
			GameStatus:  game.StatusInProgress,
			Description: *rsp.Answer,
		}, nil

	case promt.StatusError:
		return &QuestionResponse{
			GameStatus:  game.StatusInProgress,
			Description: *rsp.ErrorDescription,
		}, nil

	case promt.StatusEnd:
		return s.processEndStatus(ctx, currGame.ID, rsp)

	default:
		return nil, fmt.Errorf("invalid response status: %w", err)
	}
}

func (s *Service) processEndStatus(
	ctx context.Context,
	gameID game.ID,
	rsp promt.Response,
) (*QuestionResponse, error) {
	if err := s.repository.CompleteGame(
		ctx,
		gameID,
		game.StatusCompleted,
	); err != nil {
		return nil, fmt.Errorf("complete game: %w", err)
	}

	return &QuestionResponse{
		GameStatus:            game.StatusCompleted,
		Description:           *rsp.Description,
		Accuracy:              *rsp.Accuracy,
		AccuracyDescription:   *rsp.AccuracyDescription,
		Creativity:            *rsp.Creativity,
		CreativityDescription: *rsp.CreativityDescription,
	}, nil
}
