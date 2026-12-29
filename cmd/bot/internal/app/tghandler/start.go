package tghandler

import (
	"context"
	"fmt"

	"github.com/Mikhalevich/tg-guess-who/internal/domain/model/msginfo"
	"github.com/Mikhalevich/tgbot"
)

func (t *TGHandler) Start(
	ctx context.Context,
	msg tgbot.Message,
	operations tgbot.Operations,
) error {
	if err := t.notifier.Welcome(ctx, msginfo.ChatIDFromInt64(msg.ChatID)); err != nil {
		return fmt.Errorf("welcome msg: %w", err)
	}

	return nil
}
