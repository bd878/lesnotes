package service

import (
	"context"
	"fmt"
	"slices"

	"github.com/bd878/gallery/server/api/messages"
	"github.com/bd878/gallery/server/messages/internal/controller"
	"github.com/bd878/gallery/server/messages/pkg/model"
	users "github.com/bd878/gallery/server/users/pkg/model"
)

const (
	maxTreeDepth        = 256
	defaultTreeRadius   = 10
	defaultTreePageSize = 24
)

type treeRequest struct {
	open        map[int64]*model.TreePage
	highlighted map[int64]bool
	target      map[int64]int64
}

func (s MessagesController) ReadTree(ctx context.Context, userID, highlightID int64, highlightName string,
	rootID int64, rootName string, pairs []*model.TreePage) (*model.MessagesList, error) {

	tree := &treeRequest{
		open:        make(map[int64]*model.TreePage, len(pairs)),
		highlighted: make(map[int64]bool),
		target:      make(map[int64]int64),
	}

	for _, pair := range pairs {
		if pair == nil || pair.ID < 0 || pair.Anchor < 0 || pair.Before < 0 || pair.After < 0 || (pair.Anchor == 0 && pair.Before != 0) {
			return nil, controller.ErrInvalidTreePage
		}

		if _, exists := tree.open[pair.ID]; !exists {
			tree.open[pair.ID] = pair
		}
	}

	if highlightID == 0 && highlightName != "" {
		id, err := s.ReadMessageIDByName(ctx, userID, highlightName)
		if err != nil {
			return nil, err
		}

		highlightID = id
	}

	if highlightID != 0 {
		path, err := s.resolvePath(ctx, userID, highlightID)
		if err != nil {
			return nil, err
		}

		for i, id := range path {
			tree.highlighted[id] = true

			// ResolvePath walks from the selected note towards the root.
			var parentID int64
			if i+1 < len(path) {
				parentID = path[i+1]
			}
			tree.target[parentID] = id
		}
	}

	return s.readChildren(ctx, userID, userID, rootID, rootName, defaultTreePageSize, 0, tree)
}

func (s MessagesController) ReadChildren(ctx context.Context, viewerID, ownerID, parentID int64, limit, offset int32) (*model.MessagesList, error) {
	return s.readChildren(ctx, viewerID, ownerID, parentID, "", limit, offset, nil)
}

func (s MessagesController) readChildren(ctx context.Context, viewerID, ownerID, parentID int64, name string,
	limit, offset int32, tree *treeRequest) (*model.MessagesList, error) {

	parent := &model.Message{UserID: ownerID}
	if name != "" || parentID != 0 {
		res, err := s.client.ReadMessage(ctx, &messages.ReadMessageRequest{
			Id:      parentID,
			Name:    name,
			UserIds: []int64{viewerID},
		})
		if err != nil {
			return nil, err
		}

		parent = model.MessageFromProto(res.Message)
		if !ownsMessage(viewerID, parent) && (parent.Private || parent.ChildrenPrivate) {
			return nil, controller.ErrPrivateParent
		}
	}

	count, err := s.countChildren(ctx, viewerID, parent)
	if err != nil {
		return nil, err
	}

	parent.Count = count

	return s.readChildrenPage(ctx, viewerID, parent, limit, offset, tree, 0)
}

func ownsMessage(viewerID int64, message *model.Message) bool {
	return viewerID == message.UserID && viewerID != users.PublicUserID
}

func (s MessagesController) countChildren(ctx context.Context, viewerID int64, parent *model.Message) (int32, error) {
	res, err := s.client.CountChildren(ctx, &messages.CountChildrenRequest{
		ViewerId: viewerID,
		OwnerId:  parent.UserID,
		ParentId: parent.ID,
	})
	if err != nil {
		return 0, err
	}

	return res.Count, nil
}

func (s MessagesController) listChildren(ctx context.Context, viewerID, ownerID, parentID int64,
	limit, offset int32, tree *treeRequest) (*messages.ListChildrenResponse, int64, error) {

	req := &messages.ListChildrenRequest{
		ViewerId: viewerID,
		OwnerId:  ownerID,
		ParentId: parentID,
		Limit:    limit,
		Offset:   offset,
	}

	if tree == nil {
		page, err := s.client.ListChildren(ctx, req)
		return page, 0, err
	}

	target := tree.target[parentID]
	if branch := tree.open[parentID]; branch != nil {
		req.Anchor, req.Before, req.After = branch.Anchor, branch.Before, branch.After
		if branch.Anchor == 0 {
			req.Limit = branch.After
		}
	} else if target != 0 {
		req.Anchor, req.Before, req.After = target, defaultTreeRadius, defaultTreeRadius
	}

	delete(tree.open, parentID)
	delete(tree.target, parentID)

	page, err := s.client.ListChildren(ctx, req)
	if err != nil {
		return nil, 0, err
	}

	// A saved window can become stale after a move, deletion or new note.
	if target != 0 && req.Anchor != target && !slices.ContainsFunc(page.Messages, func(m *messages.TreeMessage) bool {
		return m.Id == target
	}) {
		req.Anchor, req.Before, req.After = target, defaultTreeRadius, defaultTreeRadius
		page, err = s.client.ListChildren(ctx, req)
		if err != nil {
			return nil, 0, err
		}
	}

	if req.Anchor != 0 && len(page.Messages) == 0 {
		req.Anchor, req.Limit = 0, defaultTreePageSize
		page, err = s.client.ListChildren(ctx, req)
		return page, 0, err
	}

	return page, req.Anchor, nil
}

func (s MessagesController) readChildrenPage(ctx context.Context, viewerID int64, parent *model.Message,
	limit, offset int32, tree *treeRequest, depth int) (*model.MessagesList, error) {

	if depth > maxTreeDepth {
		return nil, controller.ErrTreeTooDeep
	}

	page, anchor, err := s.listChildren(ctx, viewerID, parent.UserID, parent.ID, limit, offset, tree)
	if err != nil {
		return nil, err
	}

	list := &model.MessagesList{
		Messages:    make([]*model.Message, 0, len(page.Messages)),
		Name:        parent.Name,
		ID:          parent.ID,
		IsLastPage:  page.IsLastPage,
		IsFirstPage: page.Offset == 0,
		Anchor:      anchor,
		Total:       parent.Count,
		Offset:      page.Offset,
	}

	if len(page.Messages) == 0 {
		return list, nil
	}

	if tree == nil {
		// Full pages also need files, translations and the complete message text.
		ids := make([]int64, 0, len(page.Messages))
		counts := make(map[int64]int32, len(page.Messages))
		for _, child := range page.Messages {
			ids = append(ids, child.Id)
			counts[child.Id] = child.Count
		}

		notes, err := s.ReadBatchMessages(ctx, viewerID, ids)
		if err != nil {
			return nil, err
		}

		for _, note := range notes {
			if note.ParentID != parent.ID || note.UserID != parent.UserID || (!ownsMessage(viewerID, note) && note.Private) {
				continue
			}

			note.Count = counts[note.ID]
			list.Messages = append(list.Messages, note)
		}
	} else {
		list.Messages = model.MapMessagesFromProto(model.TreeMessageFromProto, page.Messages)
	}

	list.Count = int32(len(list.Messages))
	if tree == nil {
		return list, nil
	}

	for _, note := range list.Messages {
		note.Highlight = tree.highlighted[note.ID]
		if note.ChildrenPrivate && !ownsMessage(viewerID, note) {
			continue
		}

		branch := tree.open[note.ID]
		if branch == nil && tree.target[note.ID] == 0 {
			continue
		}
		if branch != nil && branch.Anchor == 0 && branch.After == 0 {
			continue
		}

		note.Messages, err = s.readChildrenPage(ctx, viewerID, note, limit, 0, tree, depth+1)
		if err != nil {
			return nil, fmt.Errorf("read children of note %d: %w", note.ID, err)
		}
	}

	return list, nil
}

func (s MessagesController) resolvePath(ctx context.Context, viewerID, id int64) ([]int64, error) {
	res, err := s.client.ResolvePath(ctx, &messages.ResolvePathRequest{ViewerId: viewerID, Id: id})
	if err != nil {
		return nil, err
	}

	return res.Ids, nil
}
