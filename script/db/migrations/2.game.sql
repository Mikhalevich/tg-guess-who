-- +migrate Up
-- SQL in section 'Up' is executed when this migration is applied

CREATE TYPE game_status AS ENUM (
    'in_progress',
    'completed'
);

CREATE TABLE game(
    id TEXT PRIMARY KEY,
    chat_id BIGINT NOT NULL,
    status game_status NOT NULL,
    secret TEXT NOT NULL,
    category TEXT NOT NULL
);

CREATE INDEX one_active_game_idx ON game(chat_id, status) WHERE status = 'in_progress';

CREATE TABLE game_message(
    id BIGINT PRIMARY KEY GENERATED ALWAYS AS IDENTITY,
    game_id TEXT NOT NULL,
    message TEXT NOT NULL,

    CONSTRAINT game_message_game_id_fk FOREIGN KEY(game_id) REFERENCES game(id)
);

CREATE INDEX game_message_game_id_idx ON game_message(game_id);

-- +migrate Down
-- SQL section 'Down' is executed when this migration is rolled back

DROP TABLE game_message;
DROP TABLE game;
DROP TYPE game_status;
