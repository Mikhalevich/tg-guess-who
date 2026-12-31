package model

import (
	"github.com/Mikhalevich/tg-guess-who/internal/domain/model/game"
	"github.com/Mikhalevich/tg-guess-who/internal/domain/model/msginfo"
)

type Game struct {
	ID       string `db:"id"`
	ChatID   int64  `db:"chat_id"`
	Status   string `db:"status"`
	Secret   string `db:"secret"`
	Category string `db:"category"`
}

func (g Game) ToDom() game.Game {
	return game.Game{
		ID:       game.IDFromString(g.ID),
		ChatID:   msginfo.ChatIDFromInt64(g.ChatID),
		Status:   game.Status(g.Status),
		Secret:   g.Secret,
		Category: g.Category,
	}
}

func ToDBGame(domGame game.Game) Game {
	return Game{
		ID:       domGame.ID.String(),
		ChatID:   domGame.ChatID.Int64(),
		Status:   domGame.Status.String(),
		Secret:   domGame.Secret,
		Category: domGame.Category,
	}
}
