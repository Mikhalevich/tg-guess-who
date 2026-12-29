package postgres

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"

	"github.com/Mikhalevich/tg-guess-who/internal/domain/service/messagesvc"
)

var (
	_ messagesvc.ButtonRepository = (*Postgres)(nil)
)

type Driver interface {
	IsConstraintError(err error, constraint string) bool
}

type Transactor interface {
	Transaction(ctx context.Context, trxFn func(ctx context.Context) error) error
	ExtContext(ctx context.Context) sqlx.ExtContext
}

type Postgres struct {
	dbDriver   Driver
	transactor Transactor
}

func New(
	dbDriver Driver,
	transactor Transactor,
) *Postgres {
	return &Postgres{
		transactor: transactor,
		dbDriver:   dbDriver,
	}
}

func (p *Postgres) Transactor() Transactor {
	return p.transactor
}

func (p *Postgres) Ping(ctx context.Context) error {
	var (
		query = `
			SELECT
				id
			FROM
				button
			LIMIT
				1
			
		`

		res []int
	)
	if err := sqlx.SelectContext(
		ctx,
		p.transactor.ExtContext(ctx),
		&res,
		query,
	); err != nil {
		return fmt.Errorf("select player table: %w", err)
	}

	return nil
}
