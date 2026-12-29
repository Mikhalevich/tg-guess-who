package setup

import (
	"context"
	"fmt"

	"github.com/Mikhalevich/tg-guess-who/cmd/bot/internal/app"
	"github.com/Mikhalevich/tg-guess-who/cmd/bot/internal/config"
)

func StartBot(ctx context.Context, cfg config.Config) error {
	if err := app.Start(
		ctx,
		cfg.Bot,
		nil,
		nil,
		func(ctx context.Context) error {
			return nil
		},
		func(ctx context.Context) error {
			return nil
		},
	); err != nil {
		return fmt.Errorf("app start: %w", err)
	}

	return nil
}
