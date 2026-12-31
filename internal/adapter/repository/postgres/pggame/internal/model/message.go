package model

import (
	"github.com/Mikhalevich/tg-guess-who/internal/domain/model/game"
)

type Message struct {
	GameID  string `db:"game_id"`
	Message string `db:"message"`
}

func ToDBMessages(gameID game.ID, rawMsgs []string) []Message {
	messages := make([]Message, 0, len(rawMsgs))

	for _, msg := range rawMsgs {
		messages = append(messages, Message{
			GameID:  gameID.String(),
			Message: msg,
		})
	}

	return messages
}
