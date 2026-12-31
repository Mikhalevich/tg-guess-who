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
	Secret                string
	Category              string
	Description           string
	Clarification         string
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
	currGame, err := s.repository.GetActiveGameByChatID(ctx, chatID)
	if err != nil {
		return nil, fmt.Errorf("get active game by chat_id: %w", err)
	}

	msgs, err := s.repository.GetMessages(ctx, currGame.ID)
	if err != nil {
		return nil, fmt.Errorf("get game messages: %w", err)
	}

	msgs = append(msgs, question)

	var llmPromt promt.Promt
	rawContent, err := s.llm.Content(
		ctx,
		llmPromt.Promt(),
		msgs,
	)

	if err != nil {
		return nil, fmt.Errorf("llm response: %w", err)
	}

	logger.FromContext(ctx).
		WithField("raw_content", rawContent).
		Info("llm raw content")

	rsp, err := llmPromt.ParseResponse(rawContent)
	if err != nil {
		return nil, fmt.Errorf("parse llm response: %w", err)
	}

	var queryResponse *QuestionResponse

	if err := s.transator.Transaction(ctx, func(ctx context.Context) error {
		if err := s.repository.AddMessages(
			ctx,
			currGame.ID,
			[]string{question, rawContent},
		); err != nil {
			return fmt.Errorf("add game messages: %w", err)
		}

		queryRsp, err := s.processResponseStatus(ctx, rsp, currGame)
		if err != nil {
			return fmt.Errorf("process response status: %w", err)
		}

		queryResponse = queryRsp

		return nil
	}); err != nil {
		return nil, fmt.Errorf("transaction: %w", err)
	}

	return queryResponse, nil
}

func (s *Service) processResponseStatus(
	ctx context.Context,
	rsp promt.Response,
	currGame game.Game,
) (*QuestionResponse, error) {
	switch rsp.Status {
	case promt.StatusInProgress:
		return &QuestionResponse{
			GameStatus:    game.StatusInProgress,
			Description:   toString(rsp.Answer),
			Clarification: toString(rsp.Clarification),
		}, nil

	case promt.StatusError:
		return &QuestionResponse{
			GameStatus:  game.StatusInProgress,
			Description: toString(rsp.ErrorDescription),
		}, nil

	case promt.StatusEnd:
		return s.processEndStatus(ctx, currGame, rsp)

	case promt.StatusStart:
		fallthrough
	default:
		return nil, fmt.Errorf("invalid response status: %v", rsp.Status)
	}
}

func (s *Service) processEndStatus(
	ctx context.Context,
	currGame game.Game,
	rsp promt.Response,
) (*QuestionResponse, error) {
	if err := s.repository.CompleteGame(
		ctx,
		currGame.ID,
		game.StatusCompleted,
	); err != nil {
		return nil, fmt.Errorf("complete game: %w", err)
	}

	return &QuestionResponse{
		GameStatus:            game.StatusCompleted,
		Secret:                currGame.Secret,
		Category:              currGame.Category,
		Description:           toString(rsp.Description),
		Accuracy:              toInt(rsp.Accuracy),
		AccuracyDescription:   toString(rsp.AccuracyDescription),
		Creativity:            toInt(rsp.Creativity),
		CreativityDescription: toString(rsp.CreativityDescription),
	}, nil
}

func toInt(i *int) int {
	if i == nil {
		return 0
	}

	return *i
}

func toString(s *string) string {
	if s == nil {
		return ""
	}

	return *s
}
