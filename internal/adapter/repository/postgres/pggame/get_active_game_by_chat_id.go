package pggame

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jmoiron/sqlx"

	"github.com/Mikhalevich/tg-guess-who/internal/adapter/repository/postgres/pggame/internal/model"
	"github.com/Mikhalevich/tg-guess-who/internal/domain/model/game"
	"github.com/Mikhalevich/tg-guess-who/internal/domain/model/msginfo"
	"github.com/Mikhalevich/tg-guess-who/internal/domain/model/perror"
)

func (p *PgGame) GetActiveGameByChatID(
	ctx context.Context,
	chatID msginfo.ChatID,
) (game.Game, error) {
	var (
		query = `
			SELECT
				id,
				chat_id,
				status,
				secret,
				category
			FROM
				game
			WHERE
				chat_id = $1 AND
				status = $2
		`

		dbGame model.Game
	)

	if err := sqlx.GetContext(
		ctx,
		p.transactor.ExtContext(ctx),
		&dbGame,
		query,
		chatID,
		game.StatusInProgress.String(),
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			//nolint:wrapcheck
			return game.Game{}, perror.NotFound("game not found")
		}

		return game.Game{}, fmt.Errorf("get context: %w", err)
	}

	return dbGame.ToDom(), nil
}
