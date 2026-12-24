package postgres

import (
	"context"
	"fmt"
	"math"

	"github.com/jackc/pgx/v5"

	"github.com/bd878/gallery/server/api/messages"
	users "github.com/bd878/gallery/server/users/pkg/model"
)

const positionStep int64 = 1024

// Child keeps the lightweight tree label and the visibility of the child list
// separate from the visibility of the message itself.
type Child struct {
	*messages.TreeMessage
	ChildrenPrivate bool
	Count           int32
}

// Serialize moves across lists of the same owner, including empty lists
// where there is no sibling row to lock.
func (r *MessagesRepository) withTreeTx(ctx context.Context, userID int64, change func(pgx.Tx) error) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock($1::bigint)", userID); err != nil {
			return err
		}

		return change(tx)
	})
}

// CreateTreeMessage inserts at the top of a list ordered by descending position.
func (r *MessagesRepository) CreateTreeMessage(ctx context.Context, userID, id, parentID int64,
	text, title, name string, private, childrenPrivate bool, createdAt, updatedAt string) error {

	if id <= 0 {
		return fmt.Errorf("invalid message id %d", id)
	}

	return r.withTreeTx(ctx, userID, func(tx pgx.Tx) error {
		if err := r.validateParent(ctx, tx, userID, id, parentID); err != nil {
			return err
		}

		position, err := r.nextPosition(ctx, tx, userID, parentID, 1)
		if err != nil {
			return err
		}

		const insert = `
INSERT INTO %s (id, user_id, parent_id, position, text, title, name, private, children_private, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
`

		_, err = tx.Exec(ctx, r.table(insert), id, userID, parentID, position,
			text, title, name, private, childrenPrivate, createdAt, updatedAt)

		return err
	})
}

// ReorderMessage places a message immediately before or after a sibling in
// display order. Parent -1 selects the sibling's parent. Parent 0 is the root.
func (r *MessagesRepository) ReorderMessage(ctx context.Context, userID, id, parentID, beforeID, afterID int64, updatedAt string) error {
	var siblingID int64
	switch {
	case beforeID > 0 && afterID == 0:
		siblingID = beforeID
	case afterID > 0 && beforeID == 0:
		siblingID = afterID
	default:
		return fmt.Errorf("provide exactly one of beforeID and afterID for message %d", id)
	}

	if id <= 0 || siblingID == id {
		return fmt.Errorf("invalid message %d or sibling %d", id, siblingID)
	}

	return r.withTreeTx(ctx, userID, func(tx pgx.Tx) error {
		// Exclude the moving message when finding the other side of the gap.
		const gap = `
SELECT m.parent_id, m.position, s.parent_id,
	CASE WHEN $4 THEN (
		SELECT MIN(position) FROM %[1]s
		WHERE user_id = $1 AND parent_id = s.parent_id AND deleted = false
		  AND id <> $2 AND position > s.position
	) ELSE s.position END AS above,
	CASE WHEN $4 THEN s.position ELSE (
		SELECT MAX(position) FROM %[1]s
		WHERE user_id = $1 AND parent_id = s.parent_id AND deleted = false
		  AND id <> $2 AND position < s.position
	) END AS below
FROM %[1]s m JOIN %[1]s s ON m.user_id = s.user_id
WHERE m.user_id = $1 AND m.id = $2 AND s.id = $3 AND m.deleted = false AND s.deleted = false
`

		var currentParent, currentPosition, destination int64
		var above, below *int64

		readGap := func() error {
			return tx.QueryRow(ctx, r.table(gap), userID, id, siblingID, beforeID != 0).
				Scan(&currentParent, &currentPosition, &destination, &above, &below)
		}

		if err := readGap(); err != nil {
			return err
		}

		if parentID != -1 && parentID != destination {
			return fmt.Errorf("sibling %d does not belong to parent %d", siblingID, parentID)
		}

		if currentParent != destination {
			if err := r.validateParent(ctx, tx, userID, id, destination); err != nil {
				return err
			}
		} else if (above == nil || *above > currentPosition) && (below == nil || *below < currentPosition) {
			// A repeated drop on the same side of this sibling is a no-op.
			return nil
		}

		position, ok := positionBetween(above, below)
		if !ok {
			if _, err := r.rebalance(ctx, tx, userID, destination); err != nil {
				return err
			}

			if err := readGap(); err != nil {
				return err
			}

			position, ok = positionBetween(above, below)
			if !ok {
				return fmt.Errorf("no space beside message %d after rebalancing", siblingID)
			}
		}

		const move = `
UPDATE %s SET parent_id = $3, position = $4, updated_at = $5
WHERE user_id = $1 AND id = $2 AND deleted = false
`

		tag, err := tx.Exec(ctx, r.table(move), userID, id, destination, position, updatedAt)
		if err != nil {
			return err
		}

		if tag.RowsAffected() == 0 {
			return pgx.ErrNoRows
		}

		return nil
	})
}

func positionBetween(above, below *int64) (int64, bool) {
	switch {
	case above == nil:
		return *below + positionStep, *below <= math.MaxInt64-positionStep
	case below == nil:
		return *above - positionStep, *above >= math.MinInt64+positionStep
	default:
		// The distance between two signed positions can exceed MaxInt64.
		gap := uint64(*above) - uint64(*below)

		return *below + int64(gap/2), gap > 1
	}
}

// DeleteTreeMessage soft-deletes one message and promotes its direct children.
func (r *MessagesRepository) DeleteTreeMessage(ctx context.Context, userID, id int64) error {
	return r.withTreeTx(ctx, userID, func(tx pgx.Tx) error {
		const markDeleted = `
UPDATE %s SET deleted = true
WHERE user_id = $1 AND id = $2 AND deleted = false
RETURNING parent_id
`

		var parentID int64
		if err := tx.QueryRow(ctx, r.table(markDeleted), userID, id).Scan(&parentID); err != nil {
			return err
		}

		return r.moveChildren(ctx, tx, userID, id, parentID)
	})
}

// RestoreTreeMessage reuses the saved position if free, otherwise it inserts at
// the top. Previously promoted children stay in their current list.
func (r *MessagesRepository) RestoreTreeMessage(ctx context.Context, userID, id int64) error {
	return r.withTreeTx(ctx, userID, func(tx pgx.Tx) error {
		const saved = `
SELECT m.parent_id, m.position, EXISTS (
	SELECT 1 FROM %[1]s s
	WHERE s.user_id = m.user_id AND s.parent_id = m.parent_id
	  AND s.position = m.position AND s.deleted = false
)
FROM %[1]s m WHERE m.user_id = $1 AND m.id = $2 AND m.deleted = true
`

		var parentID, position int64
		var occupied bool
		if err := tx.QueryRow(ctx, r.table(saved), userID, id).Scan(&parentID, &position, &occupied); err != nil {
			return err
		}

		if err := r.validateParent(ctx, tx, userID, id, parentID); err != nil {
			return err
		}

		if occupied {
			var err error
			position, err = r.nextPosition(ctx, tx, userID, parentID, 1)
			if err != nil {
				return err
			}
		}

		const restore = `
UPDATE %s SET deleted = false, position = $3
WHERE user_id = $1 AND id = $2 AND deleted = true
`

		_, err := tx.Exec(ctx, r.table(restore), userID, id, position)

		return err
	})
}

func (r *MessagesRepository) validateParent(ctx context.Context, tx pgx.Tx, userID, id, parentID int64) error {
	if parentID == 0 {
		return nil
	}

	if parentID == id || parentID < 0 {
		return fmt.Errorf("invalid parent %d for message %d", parentID, id)
	}

	// UNION stops on cycles. A valid destination reaches the root through
	// active messages of the same owner without passing through the moved node.
	const query = `
WITH RECURSIVE ancestors AS (
	SELECT id, parent_id FROM %[1]s
	WHERE user_id = $1 AND id = $2 AND deleted = false
	UNION
	SELECT m.id, m.parent_id FROM %[1]s m
	JOIN ancestors a ON m.id = a.parent_id
	WHERE m.user_id = $1 AND m.deleted = false AND m.id <> $3
)
SELECT EXISTS (SELECT 1 FROM ancestors WHERE parent_id = 0)
`

	var valid bool
	if err := tx.QueryRow(ctx, r.table(query), userID, parentID, id).Scan(&valid); err != nil {
		return err
	}

	if !valid {
		return fmt.Errorf("parent %d has no valid path to root for message %d", parentID, id)
	}

	return nil
}

// nextPosition reserves room above the current first sibling for a new message
// or a block of children promoted by a deletion.
func (r *MessagesRepository) nextPosition(ctx context.Context, tx pgx.Tx, userID, parentID, count int64) (int64, error) {
	const query = `
SELECT COALESCE(MAX(position), 0) FROM %s
WHERE user_id = $1 AND parent_id = $2 AND deleted = false
`

	var top int64
	if err := tx.QueryRow(ctx, r.table(query), userID, parentID).Scan(&top); err != nil {
		return 0, err
	}

	if count > math.MaxInt64/positionStep {
		return 0, fmt.Errorf("too many children to promote under parent %d", parentID)
	}

	if top > math.MaxInt64-count*positionStep {
		siblings, err := r.rebalance(ctx, tx, userID, parentID)
		if err != nil {
			return 0, err
		}

		if siblings > math.MaxInt64/positionStep-count {
			return 0, fmt.Errorf("no space under parent %d after rebalancing", parentID)
		}

		top = siblings * positionStep
	}

	return top + positionStep, nil
}

func (r *MessagesRepository) rebalance(ctx context.Context, tx pgx.Tx, userID, parentID int64) (int64, error) {
	const query = `
WITH ranked AS (
	SELECT id, row_number() OVER (ORDER BY position, id) AS ordinal
	FROM %[1]s WHERE user_id = $1 AND parent_id = $2 AND deleted = false
)
UPDATE %[1]s m SET position = ranked.ordinal * $3::bigint
FROM ranked WHERE m.id = ranked.id
`

	tag, err := tx.Exec(ctx, r.table(query), userID, parentID, positionStep)

	return tag.RowsAffected(), err
}

func (r *MessagesRepository) moveChildren(ctx context.Context, tx pgx.Tx, userID, id, parentID int64) error {
	const count = `
SELECT COUNT(*) FILTER (WHERE deleted = false), COUNT(*) FILTER (WHERE deleted = true)
FROM %s WHERE user_id = $1 AND parent_id = $2
`

	var active, deleted int64
	if err := tx.QueryRow(ctx, r.table(count), userID, id).Scan(&active, &deleted); err != nil {
		return err
	}

	// Deleted children need a live parent if restored, but take no positions.
	if deleted > 0 {
		const reparent = `
UPDATE %s SET parent_id = $3
WHERE user_id = $1 AND parent_id = $2 AND deleted = true
`

		if _, err := tx.Exec(ctx, r.table(reparent), userID, id, parentID); err != nil {
			return err
		}
	}

	if active == 0 {
		return nil
	}

	first, err := r.nextPosition(ctx, tx, userID, parentID, active)
	if err != nil {
		return err
	}

	// Assign the lowest new position to the last displayed child. The whole
	// block then appears above the existing siblings in its original order.
	const promote = `
WITH children AS (
	SELECT id, row_number() OVER (ORDER BY position, id) AS ordinal
	FROM %[1]s WHERE user_id = $1 AND parent_id = $2 AND deleted = false
)
UPDATE %[1]s m
SET parent_id = $3, position = $4::bigint + (children.ordinal - 1) * $5::bigint
FROM children WHERE m.id = children.id
`

	_, err = tx.Exec(ctx, r.table(promote), userID, id, parentID, first, positionStep)

	return err
}

// Apply the same visibility rules before pagination and when computing totals.
// The root has no parent record.
const visibleChildren = `
FROM %[1]s m
WHERE m.user_id = $1 AND m.parent_id = $2 AND m.deleted = false
  AND ($3 OR m.private = false)
  AND ($4::boolean IS NULL OR m.private = $4)
  AND ($2 = 0 OR EXISTS (
	SELECT 1 FROM %[1]s p
	WHERE p.user_id = $1 AND p.id = $2 AND p.deleted = false
	  AND ($3 OR p.children_private = false)
  ))
`

func (r *MessagesRepository) CountChildren(ctx context.Context, viewerID, ownerID, parentID int64, private *bool) (int32, error) {
	owner := viewerID == ownerID && viewerID != users.PublicUserID

	var count int32
	err := r.pool.QueryRow(ctx, r.table("SELECT COUNT(*)"+visibleChildren), ownerID, parentID, owner, private).Scan(&count)

	return count, err
}

// ListChildren returns a page in display order, with visible child counts and
// an indication of whether this is the last page.
func (r *MessagesRepository) ListChildren(ctx context.Context, viewerID, ownerID, parentID int64,
	limit, offset int32, private *bool) ([]*Child, bool, error) {

	if limit < 0 || offset < 0 {
		return nil, false, fmt.Errorf("invalid children page: limit %d, offset %d", limit, offset)
	}

	const query = `
SELECT m.id, m.user_id, m.name, m.private, m.title,
	CASE WHEN m.title = '' THEN m.text ELSE '' END, m.children_private,
	CASE WHEN $3 OR m.children_private = false THEN (
		SELECT COUNT(*) FROM %[1]s c
		WHERE c.user_id = m.user_id AND c.parent_id = m.id AND c.deleted = false
		  AND ($3 OR c.private = false)
		  AND ($4::boolean IS NULL OR c.private = $4)
	) ELSE 0 END
` + visibleChildren + `
ORDER BY m.position DESC, m.id DESC
LIMIT $5 OFFSET $6
`

	owner := viewerID == ownerID && viewerID != users.PublicUserID
	rows, err := r.pool.Query(ctx, r.table(query), ownerID, parentID, owner, private, int64(limit)+1, offset)
	if err != nil {
		return nil, false, err
	}

	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (*Child, error) {
		child := &Child{TreeMessage: &messages.TreeMessage{}}
		err := row.Scan(&child.Id, &child.UserId, &child.Name, &child.Private, &child.Title,
			&child.Text, &child.ChildrenPrivate, &child.Count)

		return child, err
	})
	if err != nil {
		return nil, false, err
	}

	if len(list) > int(limit) {
		return list[:limit], false, nil
	}

	return list, true, nil
}

// ResolvePath returns IDs from the selected message towards the root. A
// missing or inaccessible ancestor ends the path before that ancestor.
func (r *MessagesRepository) ResolvePath(ctx context.Context, viewerID, id int64) ([]int64, error) {
	const query = `
WITH RECURSIVE path AS (
	SELECT id, user_id, parent_id FROM %[1]s
	WHERE id = $1 AND deleted = false
	  AND ((user_id = $2 AND $2 <> $3) OR private = false)
	UNION
	SELECT m.id, m.user_id, m.parent_id FROM %[1]s m
	JOIN path p ON p.parent_id = m.id AND p.user_id = m.user_id
	WHERE p.parent_id <> 0 AND m.deleted = false
	  AND ((m.user_id = $2 AND $2 <> $3) OR (m.private = false AND m.children_private = false))
)
SELECT id, parent_id FROM path
`

	rows, err := r.pool.Query(ctx, r.table(query), id, viewerID, users.PublicUserID)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	// UNION bounds the recursion on a cycle. Reconstruct the path without
	// relying on the order in which PostgreSQL returns recursive rows.
	parents := make(map[int64]int64)
	for rows.Next() {
		var messageID, parentID int64
		if err := rows.Scan(&messageID, &parentID); err != nil {
			return nil, err
		}

		parents[messageID] = parentID
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	path := make([]int64, 0, len(parents))
	for id != 0 {
		parentID, ok := parents[id]
		if !ok {
			break
		}

		if len(path) == len(parents) {
			return nil, fmt.Errorf("cycle in message path at %d", id)
		}

		path = append(path, id)
		id = parentID
	}

	return path, nil
}
