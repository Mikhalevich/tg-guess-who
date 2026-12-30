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

type StartGameUsecase interface {
	StartGame(
		ctx context.Context,
		chatID msginfo.ChatID,
	) error
}

type GameQuestionUsecase interface {
	Question(
		ctx context.Context,
		chatID msginfo.ChatID,
		question string,
	) error
}

type Notifier interface {
	Welcome(ctx context.Context, chatID msginfo.ChatID) error
}

type ErrorNotifier interface {
	ParseError(ctx context.Context, chatID msginfo.ChatID, err error) error
}

type TGHandler struct {
	cbHanlers           map[button.Operation]cbHandler
	buttonProvider      ButtonProvider
	startGameUsecase    StartGameUsecase
	gameQuestionUsecase GameQuestionUsecase
	notifier            Notifier
	errorNotifier       ErrorNotifier
}

func New(
	buttonProvider ButtonProvider,
	startGameUsecase StartGameUsecase,
	gameQuestionUsecase GameQuestionUsecase,
	notifier Notifier,
	errorNotifier ErrorNotifier,
) *TGHandler {
	tgh := &TGHandler{
		buttonProvider:      buttonProvider,
		startGameUsecase:    startGameUsecase,
		gameQuestionUsecase: gameQuestionUsecase,
		notifier:            notifier,
		errorNotifier:       errorNotifier,
	}

	tgh.registerCBHandlers()

	return tgh
}

func (t *TGHandler) registerCBHandlers() {
	t.cbHanlers = map[button.Operation]cbHandler{}
}
