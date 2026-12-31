package pggame

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"

	"github.com/Mikhalevich/tg-guess-who/internal/adapter/repository/postgres/pggame/internal/model"
	"github.com/Mikhalevich/tg-guess-who/internal/domain/model/game"
	"github.com/Mikhalevich/tg-guess-who/internal/domain/model/perror"
)

func (p *PgGame) CreateGame(
	ctx context.Context,
	newGame game.Game,
) error {
	var (
		query = `
			INSERT INTO game (
				id,
				chat_id,
				status,
				secret,
				category
			) VALUES (
				:id,
				:chat_id,
				:status,
				:secret,
				:category
			)
		`
	)

	res, err := sqlx.NamedExecContext(
		ctx,
		p.transactor.ExtContext(ctx),
		query,
		model.ToDBGame(newGame),
	)

	if err != nil {
		return fmt.Errorf("exec query: %w", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}

	if affected == 0 {
		//nolint:wrapcheck
		return perror.NoRowsUpdated()
	}

	return nil
}
