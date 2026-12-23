-- +goose Up
CREATE INDEX threads_active_children_idx ON threads.threads (user_id, parent_id, private_message)
WHERE deleted = false;

-- +goose Down
DROP INDEX threads.threads_active_children_idx;
