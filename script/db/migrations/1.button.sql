-- +migrate Up
-- SQL in section 'Up' is executed when this migration is applied

CREATE TABLE button(
    id TEXT PRIMARY KEY,
    caption TEXT NOT NULL,
    operation TEXT NOT NULL,
    is_delete_message BOOLEAN NOT NULL,
    style TEXT NOT NULL,
    url TEXT NOT NULL,
    payload BYTEA,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- +migrate Down
-- SQL section 'Down' is executed when this migration is rolled back

DROP TABLE button;
