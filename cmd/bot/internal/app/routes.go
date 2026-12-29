package app

import (
	"github.com/Mikhalevich/tgbot"

	"github.com/Mikhalevich/tg-guess-who/cmd/bot/internal/app/tghandler"
)

func makeRoutes(tbot *tgbot.TGBot, handler *tghandler.TGHandler) {
	tbot.AddMiddleware(handler.ErrorMiddleware)

	tbot.AddTextCommand("start", handler.Start)

	tbot.AddDefaultHandler(handler.DefaultHandler)
	tbot.AddDefaultCallbackQueryHandler(handler.DefaultCallbackQuery)
}
