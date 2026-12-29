package tghandler

import (
	"context"

	"github.com/Mikhalevich/tgbot"

	"github.com/Mikhalevich/tg-guess-who/internal/domain/model/button"
	"github.com/Mikhalevich/tg-guess-who/internal/domain/model/msginfo"
)

type cbHandler func(ctx context.Context, msg tgbot.Message, btn *button.Button) error

type ButtonProvider interface {
	GetButton(ctx context.Context, id button.ID) (*button.Button, error)
}

type ErrorNotifier interface {
	ParseError(ctx context.Context, chatID msginfo.ChatID, err error) error
}

type TGHandler struct {
	cbHanlers      map[button.Operation]cbHandler
	buttonProvider ButtonProvider
	errorNotifier  ErrorNotifier
}

func New(
	buttonProvider ButtonProvider,
	errorNotifier ErrorNotifier,
) *TGHandler {
	tgh := &TGHandler{
		buttonProvider: buttonProvider,
		errorNotifier:  errorNotifier,
	}

	tgh.registerCBHandlers()

	return tgh
}

func (t *TGHandler) registerCBHandlers() {
	t.cbHanlers = map[button.Operation]cbHandler{}
}
