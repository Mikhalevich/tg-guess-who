package tghandler

import (
	"context"
	"fmt"

	"github.com/Mikhalevich/tg-guess-who/internal/domain/model/msginfo"
	"github.com/Mikhalevich/tgbot"
)

func (t *TGHandler) DefaultHandler(
	ctx context.Context,
	msg tgbot.Message,
	operations tgbot.Operations,
) error {
	if msg.Text == "" {
		return nil
	}

	if err := t.gameQuestionUsecase.Question(
		ctx,
		msginfo.ChatIDFromInt64(msg.ChatID),
		msg.Text,
	); err != nil {
		return fmt.Errorf("question: %w", err)
	}

	return nil
}
