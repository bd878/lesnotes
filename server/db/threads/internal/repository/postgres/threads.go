package postgres

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/bd878/gallery/server/api/threads"
)

type ThreadsRepository struct {
	tableName string
	pool      *pgxpool.Pool
}

func NewThreadsRepository(pool *pgxpool.Pool, tableName string) *ThreadsRepository {
	return &ThreadsRepository{tableName: tableName, pool: pool}
}

func (r *ThreadsRepository) ReadThreadByID(ctx context.Context, id, userID int64 /*may be public*/) (thread *threads.Thread, err error) {
	query := `
SELECT
	user_id,
	parent_id,
	next_id,
	prev_id,
	name,
	description,
	title,
	private,
	private_message,
	created_at,
	updated_at
FROM %s
WHERE id = $1
	AND (user_id = $2 OR private = false)
	AND deleted = false
`

	thread = &threads.Thread{
		Id: id,
	}

	var createdAt, updatedAt *time.Time

	err = r.pool.QueryRow(ctx, r.table(query), id, userID).Scan(&thread.UserId, &thread.ParentId, &thread.NextId, &thread.PrevId,
		&thread.Name, &thread.Description, &thread.Title, &thread.Private, &thread.PrivateMessage, &createdAt, &updatedAt)
	if err != nil {
		return
	}

	thread.CreatedAt = createdAt.Format(time.RFC3339)
	thread.UpdatedAt = updatedAt.Format(time.RFC3339)

	countQuery := `
SELECT COUNT(*) FROM %s
WHERE user_id = $1 AND parent_id = $2 AND deleted = false
`

	err = r.pool.QueryRow(ctx, r.table(countQuery), thread.UserId, thread.Id).Scan(&thread.Count)

	return
}

func (r *ThreadsRepository) ReadThreadByName(ctx context.Context, name string, userID int64 /*may be public*/) (thread *threads.Thread, err error) {
	query := `
SELECT
	user_id,
	id,
	parent_id,
	next_id,
	prev_id,
	description,
	title,
	private,
	private_message,
	created_at,
	updated_at
FROM %s
WHERE name = $1
	AND (user_id = $2 OR private = false)
	AND deleted = false
`

	thread = &threads.Thread{
		Name: name,
	}

	var createdAt, updatedAt *time.Time

	err = r.pool.QueryRow(ctx, r.table(query), name, userID).Scan(&thread.UserId, &thread.Id, &thread.ParentId, &thread.NextId, &thread.PrevId,
		&thread.Description, &thread.Title, &thread.Private, &thread.PrivateMessage, &createdAt, &updatedAt)
	if err != nil {
		return
	}

	thread.CreatedAt = createdAt.Format(time.RFC3339)
	thread.UpdatedAt = updatedAt.Format(time.RFC3339)

	countQuery := `
SELECT COUNT(*) FROM %s
WHERE user_id = $1 AND parent_id = $2 AND deleted = false
`

	err = r.pool.QueryRow(ctx, r.table(countQuery), thread.UserId, thread.Id).Scan(&thread.Count)

	return
}

func (r *ThreadsRepository) ListThreads(ctx context.Context, userID, parentID int64, limit, offset int32, asc bool) ([]*threads.Thread, bool, error) {
	return r.ListMessages(ctx, userID, parentID, limit, offset, asc, nil)
}

func (r *ThreadsRepository) ListMessages(ctx context.Context, userID, parentID int64, limit, offset int32, asc bool, privateMessage *bool) (list []*threads.Thread, isLastPage bool, err error) {
	if limit < 0 || offset < 0 {
		return nil, false, fmt.Errorf("invalid thread page: limit %d, offset %d", limit, offset)
	}

	options := pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}
	err = pgx.BeginTxFunc(ctx, r.pool, options, func(tx pgx.Tx) error {
		const query = `
SELECT id, name, title, private, private_message, next_id, prev_id, created_at, updated_at
FROM %s WHERE user_id = $1 AND parent_id = $2 AND deleted = false
`

		rows, err := tx.Query(ctx, r.table(query), userID, parentID)
		if err != nil {
			return err
		}

		defer rows.Close()

		// Active private notes can link two public siblings. Filter visibility during traversal.
		byNext := make(map[int64]*threads.Thread)
		for rows.Next() {
			thread := &threads.Thread{UserId: userID, ParentId: parentID}
			var createdAt, updatedAt time.Time

			err := rows.Scan(&thread.Id, &thread.Name, &thread.Title, &thread.Private,
				&thread.PrivateMessage, &thread.NextId, &thread.PrevId, &createdAt, &updatedAt)
			if err != nil {
				return err
			}

			if _, exists := byNext[thread.NextId]; exists {
				return fmt.Errorf("duplicate next_id %d under parent %d", thread.NextId, parentID)
			}

			thread.CreatedAt = createdAt.Format(time.RFC3339)
			thread.UpdatedAt = updatedAt.Format(time.RFC3339)
			byNext[thread.NextId] = thread
		}

		if err := rows.Err(); err != nil {
			return err
		}

		// Start at the last sibling, matching the order used by the notes tree.
		list = make([]*threads.Thread, 0, min(len(byNext), int(limit)))
		var nextID int64
		var visible int

		for len(byNext) > 0 {
			thread, ok := byNext[nextID]
			if !ok {
				return fmt.Errorf("broken sibling chain under parent %d at %d", parentID, nextID)
			}

			delete(byNext, nextID)
			nextID = thread.Id

			if privateMessage != nil && thread.PrivateMessage != *privateMessage {
				continue
			}

			if visible >= int(offset) && len(list) < int(limit) {
				list = append(list, thread)
			}

			visible++
		}

		isLastPage = int64(visible) <= int64(offset)+int64(limit)

		if len(list) == 0 {
			return nil
		}

		return r.loadChildCounts(ctx, tx, userID, list, privateMessage)
	})

	if err != nil {
		return nil, false, err
	}

	return list, isLastPage, nil
}

func (r *ThreadsRepository) loadChildCounts(ctx context.Context, tx pgx.Tx, userID int64, list []*threads.Thread, privateMessage *bool) error {
	ids := make([]int64, 0, len(list))
	byID := make(map[int64]*threads.Thread, len(list))

	for _, thread := range list {
		ids = append(ids, thread.Id)
		byID[thread.Id] = thread
	}

	const query = `
SELECT parent_id, COUNT(*)
FROM %s
WHERE user_id = $1 AND parent_id = ANY($2) AND deleted = false
  AND ($3::boolean IS NULL OR private_message = $3)
GROUP BY parent_id
`

	rows, err := tx.Query(ctx, r.table(query), userID, ids, privateMessage)
	if err != nil {
		return err
	}

	defer rows.Close()

	for rows.Next() {
		var id int64
		var count int32

		if err := rows.Scan(&id, &count); err != nil {
			return err
		}

		byID[id].Count = count
	}

	return rows.Err()
}

func (r *ThreadsRepository) PublishMessages(ctx context.Context, ids []int64, userID int64) (err error) {
	query := `
UPDATE %s SET private_message = false
WHERE user_id = $1 AND id = $2 AND deleted = false
`

	for _, id := range ids {
		_, err = r.pool.Exec(ctx, r.table(query), userID, id)
		if err != nil {
			slog.Error(err.Error())
		}
	}

	return
}

func (r *ThreadsRepository) PrivateMessages(ctx context.Context, ids []int64, userID int64) (err error) {
	query := `
UPDATE %s SET private_message = true
WHERE user_id = $1 AND id = $2 AND deleted = false
`

	for _, id := range ids {
		_, err = r.pool.Exec(ctx, r.table(query), userID, id)
		if err != nil {
			slog.Error(err.Error())
		}
	}

	return
}

func (r *ThreadsRepository) CountThreads(ctx context.Context, id, userID int64) (total int32, err error) {
	query := `
SELECT COUNT(*) FROM %s
WHERE user_id = $1 AND parent_id = $2 AND deleted = false
`

	err = r.pool.QueryRow(ctx, r.table(query), userID, id).Scan(&total)

	return
}

func (r *ThreadsRepository) CountMessages(ctx context.Context, id, userID int64, privateMessage *bool) (total int32, err error) {
	var query string
	if privateMessage == nil {
		query = "SELECT COUNT(*) FROM %s WHERE user_id = $1 AND parent_id = $2 AND deleted = false"
	} else if *privateMessage == true {
		query = "SELECT COUNT(*) FROM %s WHERE user_id = $1 AND parent_id = $2 AND private_message = true AND deleted = false"
	} else if *privateMessage == false {
		query = "SELECT COUNT(*) FROM %s WHERE user_id = $1 AND parent_id = $2 AND private_message = false AND deleted = false"
	}

	slog.Debug("count messages",
		slog.String("id", fmt.Sprintf("%v", id)),
		slog.String("user_id", fmt.Sprintf("%v", userID)),
		slog.String("query", fmt.Sprintf("%v", query)),
	)

	err = r.pool.QueryRow(ctx, r.table(query), userID, id).Scan(&total)

	slog.Debug("count messages", slog.String("total", fmt.Sprintf("%v", total)))

	return
}

func (r *ThreadsRepository) ReorderThread(ctx context.Context, id, userID, parentID, nextID, prevID int64, updatedAt string) (err error) {
	var tx pgx.Tx
	tx, err = r.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer func() {
		p := recover()
		switch {
		case p != nil:
			_ = tx.Rollback(ctx)
			panic(p)
		case err != nil:
			tx.Rollback(ctx)
		default:
			tx.Commit(ctx)
		}
	}()

	// validate arguments

	updateNextThread := "UPDATE %s SET prev_id = $3 WHERE user_id = $1 AND id = $2 AND deleted = false"
	updatePrevThread := "UPDATE %s SET next_id = $3 WHERE user_id = $1 AND id = $2 AND deleted = false"
	selectParentID := "SELECT parent_id FROM %s WHERE user_id = $1 AND id = $2 AND deleted = false"
	updateMe := "UPDATE %s SET parent_id = $3, next_id = $4, prev_id = $5, updated_at = $6 WHERE user_id = $1 AND id = $2 AND deleted = false"

	query := `
SELECT parent_id, next_id, prev_id FROM %s
WHERE user_id = $1 AND id = $2 AND deleted = false
`

	var currentParentID, currentNextID, currentPrevID, prevIDParent, nextIDParent int64
	err = tx.QueryRow(ctx, r.table(query), userID, id).
		Scan(&currentParentID, &currentNextID, &currentPrevID)
	if err != nil {
		slog.Debug("failed to select thread", slog.String("error", err.Error()))
		return
	}

	if prevID != 0 && nextID != 0 {
		return fmt.Errorf("either prevID or nextID must be given, not both; next_id = %d, prev_id = %d", prevID, nextID)
	}

	if prevID == id {
		return fmt.Errorf("prevID == id: %d, %d", prevID, id)
	}
	if nextID == id {
		return fmt.Errorf("nextID == id: %d, %d", nextID, id)
	}
	if parentID == id {
		return fmt.Errorf("parentID == id: %d, %d", parentID, id)
	}

	if prevID != 0 {
		err = tx.QueryRow(ctx, r.table(selectParentID), userID, prevID).Scan(&prevIDParent)
		if err != nil {
			slog.Debug("failed to get prev id parent", slog.String("error", err.Error()))
			return
		}
	}

	if nextID != 0 {
		err = tx.QueryRow(ctx, r.table(selectParentID), userID, nextID).Scan(&nextIDParent)
		if err != nil {
			slog.Debug("failed to get next id parent", slog.String("error", err.Error()))
			return
		}
	}

	if parentID != -1 {
		if prevID != 0 && prevIDParent != parentID {
			return fmt.Errorf("prevIDParent != parentID: %d != %d", prevIDParent, parentID)
		}

		if nextID != 0 && nextIDParent != parentID {
			return fmt.Errorf("nextIDParent != parentID: %d != %d", nextIDParent, parentID)
		}
	} else {
		if prevID != 0 {
			parentID = prevIDParent
		}

		if nextID != 0 {
			parentID = nextIDParent
		}
	}

	parentQuery := `
SELECT parent_id FROM %s
WHERE user_id = $1 AND id = $2 AND deleted = false
`

	// validate parent
	threadID := parentID
	for threadID != 0 {
		if id == threadID {
			return fmt.Errorf("new parent %d is a relative of thread %d", parentID, id)
		}

		err = tx.QueryRow(ctx, r.table(parentQuery), userID, threadID).Scan(&threadID)
		if err != nil {
			return
		}
	}

	if err := r.unlinkThread(ctx, tx, userID, currentParentID, id, currentPrevID, currentNextID); err != nil {
		return err
	}

	// reorder
	if prevID != 0 {
		// reorder before

		query := `
SELECT next_id FROM %s
WHERE user_id = $1 AND id = $2 AND deleted = false
`

		var nextID int64

		err = tx.QueryRow(ctx, r.table(query), userID, prevID).
			Scan(&nextID)
		if err != nil {
			slog.Debug("failed to get next id of prev id", slog.String("prev_id", fmt.Sprintf("%v", prevID)), slog.String("error", err.Error()))
			return
		}

		_, err = tx.Exec(ctx, r.table(updatePrevThread), userID, prevID, id)
		if err != nil {
			return
		}

		_, err = tx.Exec(ctx, r.table(updateNextThread), userID, nextID, id)
		if err != nil {
			return
		}

		_, err = tx.Exec(ctx, r.table(updateMe), userID, id, parentID, nextID, prevID, updatedAt)

		return

	} else if nextID != 0 {
		// reorder after

		query := `
SELECT prev_id FROM %s
WHERE user_id = $1 AND id = $2 AND deleted = false
`

		var prevID int64

		err = tx.QueryRow(ctx, r.table(query), userID, nextID).
			Scan(&prevID)
		if err != nil {
			slog.Debug("failed to get prev id of next id", slog.String("next_id", fmt.Sprintf("%v", nextID)), slog.String("error", err.Error()))
			return
		}

		_, err = tx.Exec(ctx, r.table(updatePrevThread), userID, prevID, id)
		if err != nil {
			return
		}

		_, err = tx.Exec(ctx, r.table(updateNextThread), userID, nextID, id)
		if err != nil {
			return
		}

		_, err = tx.Exec(ctx, r.table(updateMe), userID, id, parentID, nextID, prevID, updatedAt)

		return

	}
	// end reorder

	return
}

func (r *ThreadsRepository) AppendThread(ctx context.Context, id, userID, parentID int64, name, description, title string, private bool, createdAt, updatedAt string) error {
	const insert = "INSERT INTO %s(id, user_id, parent_id, name, description, title, private, next_id, prev_id, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)"
	const selectLastThread = "SELECT id FROM %s WHERE user_id = $1 AND parent_id = $2 AND next_id = 0 AND deleted = false"
	const updateLastThread = "UPDATE %s SET next_id = $4 WHERE user_id = $1 AND id = $2 AND parent_id = $3 AND deleted = false"

	return pgx.BeginTxFunc(ctx, r.pool, pgx.TxOptions{}, func(tx pgx.Tx) error {
		var lastThreadID int64
		err := tx.QueryRow(ctx, r.table(selectLastThread), userID, parentID).Scan(&lastThreadID)
		switch err {
		case nil:
			if _, err := tx.Exec(ctx, r.table(updateLastThread), userID, lastThreadID, parentID, id); err != nil {
				return err
			}
		case pgx.ErrNoRows:
			// first thread nad no predecessor
		default:
			return err
		}
		_, err = tx.Exec(ctx, r.table(insert), id, userID, parentID, name, description, title, private, 0, lastThreadID, createdAt, updatedAt)
		return err
	})
}

func (r *ThreadsRepository) UpdateThread(ctx context.Context, id, userID int64, name, description, title *string, updatedAt string) (err error) {
	const query = "UPDATE %s SET name = $3, description = $4, title = $5, updated_at = $6 WHERE user_id = $1 AND id = $2 AND deleted = false"

	_, err = r.pool.Exec(ctx, r.table(query), userID, id, name, description, title, updatedAt)

	return
}

func (r *ThreadsRepository) PrivateThread(ctx context.Context, id, userID int64, updatedAt string) (err error) {
	query := "UPDATE %s SET private = true, updated_at = $3 WHERE user_id = $1 AND id = $2 AND deleted = false"

	_, err = r.pool.Exec(ctx, r.table(query), userID, id, updatedAt)

	return
}

func (r *ThreadsRepository) PublishThread(ctx context.Context, id, userID int64, updatedAt string) (err error) {
	query := "UPDATE %s SET private = false, updated_at = $3 WHERE user_id = $1 AND id = $2 AND deleted = false"

	_, err = r.pool.Exec(ctx, r.table(query), userID, id, updatedAt)

	return
}

func (r *ThreadsRepository) RestoreThread(ctx context.Context, id, userID int64) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		const selectDeleted = "SELECT parent_id, prev_id, next_id FROM %s WHERE user_id = $1 AND id = $2 AND deleted = true"

		var parentID, prevID, nextID int64
		err := tx.QueryRow(ctx, r.table(selectDeleted), userID, id).Scan(&parentID, &prevID, &nextID)
		if err != nil {
			return err
		}

		if prevID == 0 && nextID != 0 {
			// A former first sibling goes before the current first sibling.
			const first = "SELECT id FROM %s WHERE user_id = $1 AND parent_id = $2 AND prev_id = 0 AND deleted = false"

			err = tx.QueryRow(ctx, r.table(first), userID, parentID).Scan(&nextID)
		} else {
			// Prefer the original gap if its neighbors are still adjacent. Otherwise append.
			const previous = `
SELECT id, next_id FROM %s
WHERE user_id = $1 AND parent_id = $2 AND deleted = false
  AND ((id = $3 AND next_id = $4) OR next_id = 0)
ORDER BY (next_id = 0) LIMIT 1
`

			err = tx.QueryRow(ctx, r.table(previous), userID, parentID, prevID, nextID).Scan(&prevID, &nextID)
		}

		if err == pgx.ErrNoRows {
			prevID, nextID = 0, 0
		} else if err != nil {
			return err
		}

		if prevID != 0 {
			const linkPrev = "UPDATE %s SET next_id = $4 WHERE user_id = $1 AND parent_id = $2 AND id = $3 AND next_id = $5 AND deleted = false"

			tag, err := tx.Exec(ctx, r.table(linkPrev), userID, parentID, prevID, id, nextID)
			if err != nil {
				return err
			}

			if tag.RowsAffected() != 1 {
				return fmt.Errorf("cannot link previous sibling %d to restored thread %d", prevID, id)
			}
		}

		if nextID != 0 {
			const linkNext = "UPDATE %s SET prev_id = $4 WHERE user_id = $1 AND parent_id = $2 AND id = $3 AND prev_id = $5 AND deleted = false"

			tag, err := tx.Exec(ctx, r.table(linkNext), userID, parentID, nextID, id, prevID)
			if err != nil {
				return err
			}

			if tag.RowsAffected() != 1 {
				return fmt.Errorf("cannot link next sibling %d to restored thread %d", nextID, id)
			}
		}

		const restore = "UPDATE %s SET deleted = false, prev_id = $3, next_id = $4 WHERE user_id = $1 AND id = $2"

		_, err = tx.Exec(ctx, r.table(restore), userID, id, prevID, nextID)

		return err
	})
}

func (r *ThreadsRepository) DeleteThread(ctx context.Context, id, userID int64) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		const markDeleted = `
UPDATE %s SET deleted = true
WHERE user_id = $1 AND id = $2 AND deleted = false
RETURNING parent_id, prev_id, next_id
`

		var parentID, prevID, nextID int64
		err := tx.QueryRow(ctx, r.table(markDeleted), userID, id).Scan(&parentID, &prevID, &nextID)
		if err != nil {
			return err
		}

		if err := r.unlinkThread(ctx, tx, userID, parentID, id, prevID, nextID); err != nil {
			return err
		}

		return r.moveChildren(ctx, tx, userID, id, parentID)
	})
}

func (r *ThreadsRepository) unlinkThread(ctx context.Context, tx pgx.Tx, userID, parentID, id, prevID, nextID int64) error {
	if prevID != 0 {
		const linkPrev = `
UPDATE %s SET next_id = $4
WHERE user_id = $1 AND parent_id = $2 AND id = $3 AND next_id = $5 AND deleted = false
`

		tag, err := tx.Exec(ctx, r.table(linkPrev), userID, parentID, prevID, nextID, id)
		if err != nil {
			return err
		}

		if tag.RowsAffected() != 1 {
			return fmt.Errorf("cannot unlink thread %d from previous sibling %d", id, prevID)
		}
	}

	if nextID != 0 {
		const linkNext = `
UPDATE %s SET prev_id = $4
WHERE user_id = $1 AND parent_id = $2 AND id = $3 AND prev_id = $5 AND deleted = false
`

		tag, err := tx.Exec(ctx, r.table(linkNext), userID, parentID, nextID, prevID, id)
		if err != nil {
			return err
		}

		if tag.RowsAffected() != 1 {
			return fmt.Errorf("cannot unlink thread %d from next sibling %d", id, nextID)
		}
	}

	return nil
}

func (r *ThreadsRepository) moveChildren(ctx context.Context, tx pgx.Tx, userID, id, parentID int64) error {
	// An active child list must have exactly one first child.
	const firstChild = `
SELECT array_agg(id) FILTER (WHERE prev_id = 0)
FROM %s WHERE user_id = $1 AND parent_id = $2 AND deleted = false
GROUP BY parent_id
`

	var firstIDs []int64
	var lastID int64
	switch err := tx.QueryRow(ctx, r.table(firstChild), userID, id).Scan(&firstIDs); err {
	case pgx.ErrNoRows:
		// No active children to link. Deleted children still move below.
	case nil:
		if len(firstIDs) != 1 {
			return fmt.Errorf("expected one first child under thread %d, found %d", id, len(firstIDs))
		}

		const linkLast = `
UPDATE %s SET next_id = $3
WHERE user_id = $1 AND parent_id = $2 AND next_id = 0 AND deleted = false
RETURNING id
`

		rows, err := tx.Query(ctx, r.table(linkLast), userID, parentID, firstIDs[0])
		if err != nil {
			return err
		}

		lastID, err = pgx.CollectExactlyOneRow(rows, pgx.RowTo[int64])
		if err != nil && err != pgx.ErrNoRows {
			return fmt.Errorf("link children of thread %d under parent %d: %w", id, parentID, err)
		}
	default:
		return err
	}

	const move = `
UPDATE %s
SET parent_id = $3,
    prev_id = CASE WHEN deleted = false AND prev_id = 0 THEN $4 ELSE prev_id END
WHERE user_id = $1 AND parent_id = $2
`

	_, err := tx.Exec(ctx, r.table(move), userID, id, parentID, lastID)

	return err
}

func (r *ThreadsRepository) ResolveThread(ctx context.Context, id, userID int64) ([]*threads.PathStep, error) {
	// UNION visits each ancestor once, even if a broken parent link forms a cycle.
	const query = `
WITH RECURSIVE path AS (
	SELECT id, parent_id, name, private, title FROM %[1]s
	WHERE id = $1 AND deleted = false AND (user_id = $2 OR private = false)
	UNION
	SELECT t.id, t.parent_id, t.name, t.private, t.title
	FROM %[1]s t JOIN path p ON t.id = p.parent_id
	WHERE p.parent_id <> 0 AND t.deleted = false AND (t.user_id = $2 OR t.private = false)
)
SELECT id, parent_id, name, private, title FROM path
`

	rows, err := r.pool.Query(ctx, r.table(query), id, userID)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	type ancestor struct {
		parentID int64
		step     *threads.PathStep
	}

	byID := make(map[int64]ancestor)
	for rows.Next() {
		step := &threads.PathStep{}
		var parentID int64

		if err := rows.Scan(&step.Id, &parentID, &step.Name, &step.Private, &step.Title); err != nil {
			return nil, err
		}

		byID[step.Id] = ancestor{parentID: parentID, step: step}
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	path := make([]*threads.PathStep, 0, len(byID)+1)
	for id != 0 {
		node, ok := byID[id]
		if !ok {
			// Stop at an inaccessible or missing ancestor.
			return path, nil
		}

		if len(path) == len(byID) {
			return nil, fmt.Errorf("cycle in thread path at %d", id)
		}

		path = append(path, node.step)
		id = node.parentID
	}

	return append(path, &threads.PathStep{Private: true}), nil
}

func (r ThreadsRepository) table(query string) string {
	return fmt.Sprintf(query, r.tableName)
}
