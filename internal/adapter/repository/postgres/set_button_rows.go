package postgres

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"

	"github.com/Mikhalevich/tg-guess-who/internal/adapter/repository/postgres/model"
	"github.com/Mikhalevich/tg-guess-who/internal/domain/model/button"
	"github.com/Mikhalevich/tg-guess-who/internal/domain/model/perror"
)

func (p *Postgres) SetButtonRows(
	ctx context.Context,
	rows ...button.ButtonRow,
) error {
	var (
		query = `
			INSERT INTO button(
				id,
				caption,
				operation,
				is_delete_message,
				style,
				payload
			) VALUES (
				:id,
				:caption,
				:operation,
				:is_delete_message,
				:style,
				:payload
			) ON CONFLICT(id)
				DO UPDATE SET
					caption = EXCLUDED.caption,
					operation = EXCLUDED.operation,
					is_delete_message = EXCLUDED.is_delete_message,
					style = EXCLUDED.style,
					payload = EXCLUDED.payload,
					created_at = CURRENT_TIMESTAMP
		`

		dbRows = model.ToDBButtons(rows)
	)

	if len(dbRows) == 0 {
		return nil
	}

	res, err := sqlx.NamedExecContext(
		ctx,
		p.transactor.ExtContext(ctx),
		query,
		dbRows,
	)
	if err != nil {
		return fmt.Errorf("insert buttons: %w", err)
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
