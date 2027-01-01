-- +goose Up
CREATE TABLE files_stream.outbox
(
	id           text PRIMARY KEY,
	name         text NOT NULL,
	subject      text NOT NULL,
	data         bytea NOT NULL,
	published_at timestamptz
);

CREATE INDEX files_unpublished_idx ON files_stream.outbox (published_at) WHERE published_at IS NULL;

-- +goose Down
DROP TABLE files_stream.outbox;
