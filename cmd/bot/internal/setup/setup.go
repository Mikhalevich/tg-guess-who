package setup

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/go-telegram/bot"
	"github.com/jmoiron/sqlx"
	"github.com/uptrace/opentelemetry-go-extra/otelsql"

	"github.com/Mikhalevich/tg-guess-who/cmd/bot/internal/app"
	"github.com/Mikhalevich/tg-guess-who/cmd/bot/internal/config"
	"github.com/Mikhalevich/tg-guess-who/internal/adapter/llm/openrouter"
	"github.com/Mikhalevich/tg-guess-who/internal/adapter/messagesender"
	"github.com/Mikhalevich/tg-guess-who/internal/adapter/repository/postgres/driver"
	"github.com/Mikhalevich/tg-guess-who/internal/adapter/repository/postgres/pgbutton"
	"github.com/Mikhalevich/tg-guess-who/internal/adapter/repository/postgres/pggame"
	"github.com/Mikhalevich/tg-guess-who/internal/adapter/repository/postgres/transaction"
	"github.com/Mikhalevich/tg-guess-who/internal/domain/service/gamesvc"
	"github.com/Mikhalevich/tg-guess-who/internal/domain/service/messagesvc"
	"github.com/Mikhalevich/tg-guess-who/internal/domain/service/notificationsvc"
	"github.com/Mikhalevich/tg-guess-who/internal/domain/usecase/question"
	"github.com/Mikhalevich/tg-guess-who/internal/domain/usecase/startgame"
)

func StartBot(ctx context.Context, cfg config.Config) error {
	botAPI, err := bot.New(cfg.Bot.Token, bot.WithSkipGetMe())
	if err != nil {
		return fmt.Errorf("creating bot api: %w", err)
	}

	dbConn, driver, dbCleanup, err := MakePgConnection(ctx, cfg.Postgres)
	if err != nil {
		return fmt.Errorf("make postgres: %w", err)
	}
	defer dbCleanup()

	openRouterLLM, err := openrouter.New(cfg.OpenRouter.Model, cfg.OpenRouter.Token)
	if err != nil {
		return fmt.Errorf("create gemma4 llm provider: %w", err)
	}

	var (
		sqlxDBConn = sqlx.NewDb(dbConn, driver)
		transactor = transaction.New(transaction.NewSqlxDB(sqlxDBConn))

		msgSender           = messagesender.New(botAPI)
		messageService      = messagesvc.New(msgSender, msgSender, pgbutton.New(transactor))
		gameService         = gamesvc.New(transactor, pggame.New(transactor), openRouterLLM)
		notificationService = notificationsvc.New(
			messageService,
			msgSender,
		)

		startGameUsecase    = startgame.New(gameService, notificationService)
		gameQuestionUsecase = question.New(gameService, notificationService)
	)

	if err := app.Start(
		ctx,
		cfg.Bot,
		messageService,
		startGameUsecase,
		gameQuestionUsecase,
		notificationService,
		notificationService,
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

func MakePgConnection(ctx context.Context, cfg config.Postgres) (*sql.DB, string, func(), error) {
	driver := driver.NewPgx()

	dbConn, err := otelsql.Open(driver.Name(), cfg.Connection)
	if err != nil {
		return nil, "", nil, fmt.Errorf("open database: %w", err)
	}

	if err := dbConn.PingContext(ctx); err != nil {
		return nil, "", nil, fmt.Errorf("ping: %w", err)
	}

	return dbConn, driver.Name(), func() {
		dbConn.Close()
	}, nil
}
