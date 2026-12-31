package pggame

import (
	"context"

	"github.com/jmoiron/sqlx"

	"github.com/Mikhalevich/tg-guess-who/internal/domain/service/gamesvc"
)

var (
	_ gamesvc.Repository = (*PgGame)(nil)
)

type Transactor interface {
	ExtContext(ctx context.Context) sqlx.ExtContext
}

type PgGame struct {
	transactor Transactor
}

func New(
	transactor Transactor,
) *PgGame {
	return &PgGame{
		transactor: transactor,
	}
}
