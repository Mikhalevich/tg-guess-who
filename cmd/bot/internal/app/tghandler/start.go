package tghandler

import (
	"context"
	"fmt"

	"github.com/Mikhalevich/tgbot"
)

func (t *TGHandler) Start(
	ctx context.Context,
	msg tgbot.Message,
	operations tgbot.Operations,
) error {
	operations.SendMessage(ctx, msg.ChatID, fmt.Sprintf("start message: %s", msg.Text))

	return nil
}
