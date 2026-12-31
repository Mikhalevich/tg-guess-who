package pggame

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"

	"github.com/Mikhalevich/tg-guess-who/internal/adapter/repository/postgres/pggame/internal/model"
	"github.com/Mikhalevich/tg-guess-who/internal/domain/model/game"
	"github.com/Mikhalevich/tg-guess-who/internal/domain/model/perror"
)

func (p *PgGame) AddMessages(
	ctx context.Context,
	gameID game.ID,
	msgs []string,
) error {
	var (
		query = `
			INSERT INTO game_message (
				game_id,
				message
			) VALUES (
				:game_id,
				:message
			)
		`
	)

	res, err := sqlx.NamedExecContext(
		ctx,
		p.transactor.ExtContext(ctx),
		query,
		model.ToDBMessages(gameID, msgs),
	)

	if err != nil {
		return fmt.Errorf("query exec: %w", err)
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
