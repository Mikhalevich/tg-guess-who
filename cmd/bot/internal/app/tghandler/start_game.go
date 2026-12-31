package tghandler

import (
	"context"
	"fmt"

	"github.com/Mikhalevich/tgbot"

	"github.com/Mikhalevich/tg-guess-who/internal/domain/model/msginfo"
)

func (t *TGHandler) StartGame(
	ctx context.Context,
	msg tgbot.Message,
	operations tgbot.Operations,
) error {
	if err := t.startGameUsecase.StartGame(ctx, msginfo.ChatIDFromInt64(msg.ChatID)); err != nil {
		return fmt.Errorf("start game: %w", err)
	}

	return nil
}
