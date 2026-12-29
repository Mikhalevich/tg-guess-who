package tghandler

import (
	"context"
	"fmt"

	"github.com/Mikhalevich/tgbot"
)

func (t *TGHandler) DefaultHandler(ctx context.Context, msg tgbot.Message, operations tgbot.Operations) error {
	operations.SendMessage(ctx, msg.ChatID, fmt.Sprintf("echo for: %s", msg.Text))

	return nil
}
