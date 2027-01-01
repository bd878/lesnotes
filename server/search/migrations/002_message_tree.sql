-- +goose Up
ALTER TABLE search.messages
	ADD COLUMN parent_id bigint NOT NULL DEFAULT 0 CHECK (parent_id >= 0 AND parent_id <> id),
	ADD COLUMN children_private bool NOT NULL DEFAULT true;

UPDATE search.messages m
SET parent_id = t.parent_id, children_private = t.private
FROM search.threads t
WHERE t.id = m.id AND t.user_id = m.user_id;

CREATE INDEX search_messages_parent_idx ON search.messages (user_id, parent_id);

DROP TABLE search.threads;

-- +goose Down
CREATE TABLE IF NOT EXISTS search.threads
(
	id           bigint       UNIQUE NOT NULL,    -- thread id (aka message id)
	user_id      bigint       NOT NULL,
	parent_id    bigint       NOT NULL DEFAULT 0, -- thread id (aka message id)
	name         VARCHAR(256) UNIQUE NOT NULL,
	description  TEXT         NOT NULL DEFAULT '',
	private      bool         NOT NULL DEFAULT true,
	created_at   timestamptz  NOT NULL DEFAULT NOW(),
	updated_at   timestamptz  NOT NULL DEFAULT NOW(),
	PRIMARY KEY(id)
);

INSERT INTO search.threads (id, user_id, parent_id, name, private, created_at, updated_at)
SELECT id, user_id, parent_id, name, children_private, created_at, updated_at
FROM search.messages;

ALTER TABLE search.messages
	DROP COLUMN children_private,
	DROP COLUMN parent_id;
