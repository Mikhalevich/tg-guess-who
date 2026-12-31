package pgbutton

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"

	"github.com/Mikhalevich/tg-guess-who/internal/adapter/repository/postgres/pgbutton/internal/model"
	"github.com/Mikhalevich/tg-guess-who/internal/domain/model/button"
	"github.com/Mikhalevich/tg-guess-who/internal/domain/model/perror"
)

func (p *PgButton) SetButtonRows(
	ctx context.Context,
	rows ...button.ButtonRow,
) error {
	dbButtons := model.ToDBButtons(rows...)
	if len(dbButtons) == 0 {
		return nil
	}

	var (
		query = `
			INSERT INTO button(
				id,
				caption,
				operation,
				is_delete_message,
				style,
				url,
				payload
			) VALUES (
				:id,
				:caption,
				:operation,
				:is_delete_message,
				:style,
				:url,
				:payload
			)
			ON CONFLICT (id) DO UPDATE SET
				caption = EXCLUDED.caption,
				operation = EXCLUDED.operation,
				is_delete_message = EXCLUDED.is_delete_message,
				style = EXCLUDED.style,
				url = EXCLUDED.url,
				payload = EXCLUDED.payload,
				created_at = CURRENT_TIMESTAMP
		`
	)

	res, err := sqlx.NamedExecContext(
		ctx,
		p.transactor.ExtContext(ctx),
		query,
		dbButtons,
	)

	if err != nil {
		return fmt.Errorf("named exec: %w", err)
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
