-- +goose Up
-- Parent 0 is the root. Existing rows get their tree order during the data migration.
ALTER TABLE messages.messages
	ADD COLUMN parent_id bigint NOT NULL DEFAULT 0 CHECK (parent_id >= 0 AND parent_id <> id),
	ADD COLUMN position bigint NOT NULL DEFAULT 0,
	ADD COLUMN children_private bool NOT NULL DEFAULT true;

CREATE INDEX messages_active_children_idx
	ON messages.messages (user_id, parent_id, position DESC, id DESC)
	WHERE deleted = false;

-- +goose Down
DROP INDEX messages.messages_active_children_idx;

ALTER TABLE messages.messages
	DROP COLUMN children_private,
	DROP COLUMN position,
	DROP COLUMN parent_id;
