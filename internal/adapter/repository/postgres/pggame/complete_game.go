package pggame

import (
	"context"
	"fmt"

	"github.com/Mikhalevich/tg-guess-who/internal/domain/model/game"
	"github.com/Mikhalevich/tg-guess-who/internal/domain/model/perror"
	"github.com/jmoiron/sqlx"
)

func (p *PgGame) CompleteGame(
	ctx context.Context,
	gameID game.ID,
	status game.Status,
) error {
	var (
		query = `
			UPDATE game SET
				status = :status
			WHERE
				id = :id
		`
	)

	res, err := sqlx.NamedExecContext(
		ctx,
		p.transactor.ExtContext(ctx),
		query,
		map[string]any{
			"status": status.String(),
			"id":     gameID.String(),
		},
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
