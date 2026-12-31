package pggame

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"

	"github.com/Mikhalevich/tg-guess-who/internal/domain/model/game"
)

func (p *PgGame) GetMessages(
	ctx context.Context,
	gameID game.ID,
) ([]string, error) {
	var (
		query = `
			SELECT
				message
			FROM
				game_message
			WHERE
				game_id = $1
			ORDER BY
				id
		`

		msgs []string
	)

	if err := sqlx.SelectContext(
		ctx,
		p.transactor.ExtContext(ctx),
		&msgs,
		query,
		gameID.String(),
	); err != nil {
		return nil, fmt.Errorf("select messages: %w", err)
	}

	return msgs, nil
}
