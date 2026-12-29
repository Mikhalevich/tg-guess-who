package tghandler

import (
	"context"
	"fmt"

	"github.com/Mikhalevich/tgbot"

	"github.com/Mikhalevich/tg-guess-who/internal/domain/model/msginfo"
)

func (t *TGHandler) ErrorMiddleware(next tgbot.Handler) tgbot.Handler {
	return tgbot.Handler(func(ctx context.Context, msg tgbot.Message, operations tgbot.Operations) error {
		if err := next(ctx, msg, operations); err != nil {
			if err := t.errorNotifier.ParseError(
				ctx,
				msginfo.ChatIDFromInt64(msg.ChatID),
				err,
			); err != nil {
				return fmt.Errorf("parse error: %w", err)
			}
		}

		return nil
	})
}
