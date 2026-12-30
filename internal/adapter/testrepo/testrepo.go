package testrepo

import (
	"context"

	"github.com/Mikhalevich/tg-guess-who/internal/domain/model/game"
	"github.com/Mikhalevich/tg-guess-who/internal/domain/model/msginfo"
	"github.com/Mikhalevich/tg-guess-who/internal/domain/model/perror"
)

type testRepo struct {
	games    map[game.ID]game.Game
	gameMsgs map[game.ID][]string
}

func New() *testRepo {
	return &testRepo{
		games:    make(map[game.ID]game.Game),
		gameMsgs: make(map[game.ID][]string),
	}
}

func (t *testRepo) CreateGame(ctx context.Context, gm game.Game) error {
	t.games[gm.ID] = gm

	return nil
}

func (t *testRepo) CompleteGame(ctx context.Context, gameID game.ID, status game.Status) error {
	delete(t.games, gameID)
	delete(t.gameMsgs, gameID)

	return nil
}

func (t *testRepo) GetActiveGameByChatID(
	ctx context.Context,
	chatID msginfo.ChatID,
) (game.Game, error) {
	for _, game := range t.games {
		if game.ChatID == chatID {
			return game, nil
		}
	}

	return game.Game{}, perror.NotFound("game not found")
}

func (t *testRepo) AddGameMessages(ctx context.Context, gameID game.ID, msgs []string) error {
	t.gameMsgs[gameID] = append(t.gameMsgs[gameID], msgs...)

	return nil
}

func (t *testRepo) GetGameMessages(ctx context.Context, gameID game.ID) ([]string, error) {
	return t.gameMsgs[gameID], nil
}
