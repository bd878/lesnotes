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
	open map[int64]*model.TreePage
	path map[int64]int64
}

func (s MessagesController) ReadTree(ctx context.Context, userID, highlightID int64, highlightName string,
	rootID int64, rootName string, pairs []*model.TreePage) (*model.MessagesList, error) {

	tree := &treeRequest{
		open: make(map[int64]*model.TreePage, len(pairs)),
		path: make(map[int64]int64),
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
			// ResolvePath walks from the selected note towards the root.
			var parentID int64
			if i+1 < len(path) {
				parentID = path[i+1]
			}
			tree.path[parentID] = id
		}
	}

	parent := &model.Message{UserID: userID}
	if rootName != "" || rootID != 0 {
		res, err := s.client.ReadMessage(ctx, &messages.ReadMessageRequest{
			Id:      rootID,
			Name:    rootName,
			UserIds: []int64{userID},
		})
		if err != nil {
			return nil, err
		}

		parent = model.MessageFromProto(res.Message)
		if !ownsMessage(userID, parent) && (parent.Private || parent.ChildrenPrivate) {
			return nil, controller.ErrPrivateParent
		}
	}

	count, err := s.countChildren(ctx, userID, parent)
	if err != nil {
		return nil, err
	}

	parent.Count = count

	return s.readChildrenPage(ctx, userID, parent, tree, 0)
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

func (s MessagesController) listChildren(ctx context.Context, viewerID, ownerID, parentID, target int64,
	branch *model.TreePage) (*messages.ListChildrenResponse, int64, error) {

	req := &messages.ListChildrenRequest{
		ViewerId: viewerID,
		OwnerId:  ownerID,
		ParentId: parentID,
	}

	// Keep the saved window while it still contains the selected note.
	if branch != nil {
		req.Anchor, req.Before, req.After = branch.Anchor, branch.Before, branch.After
		page, err := s.client.ListChildren(ctx, req)
		if err != nil {
			return nil, 0, err
		}

		if target == 0 && (branch.Anchor == 0 || len(page.Messages) > 0) {
			return page, branch.Anchor, nil
		}

		if target != 0 && slices.ContainsFunc(page.Messages, func(m *messages.TreeMessage) bool {
			return m.Id == target
		}) {
			return page, branch.Anchor, nil
		}
	}

	// An empty anchored page means the anchor is no longer a visible child.
	if target != 0 && target != req.Anchor {
		req.Anchor, req.Before, req.After = target, defaultTreeRadius, defaultTreeRadius
		page, err := s.client.ListChildren(ctx, req)
		if err != nil {
			return nil, 0, err
		}

		if len(page.Messages) > 0 {
			return page, target, nil
		}
	}

	req.Anchor, req.Before, req.After = 0, 0, defaultTreePageSize
	page, err := s.client.ListChildren(ctx, req)
	return page, 0, err
}

func (s MessagesController) readChildrenPage(ctx context.Context, viewerID int64, parent *model.Message,
	tree *treeRequest, depth int) (*model.MessagesList, error) {

	if depth > maxTreeDepth {
		return nil, controller.ErrTreeTooDeep
	}

	target := tree.path[parent.ID]
	branch := tree.open[parent.ID]
	delete(tree.open, parent.ID)
	delete(tree.path, parent.ID)

	page, anchor, err := s.listChildren(ctx, viewerID, parent.UserID, parent.ID, target, branch)
	if err != nil {
		return nil, err
	}

	list := &model.MessagesList{
		Messages:    model.MapMessagesFromProto(model.TreeMessageFromProto, page.Messages),
		Name:        parent.Name,
		ID:          parent.ID,
		IsLastPage:  page.IsLastPage,
		IsFirstPage: page.Offset == 0,
		Anchor:      anchor,
		Total:       parent.Count,
		Offset:      page.Offset,
		Count:       int32(len(page.Messages)),
	}

	for _, note := range list.Messages {
		note.Highlight = note.ID == target

		if note.ChildrenPrivate && !ownsMessage(viewerID, note) {
			continue
		}

		branch := tree.open[note.ID]
		if branch == nil && tree.path[note.ID] == 0 {
			continue
		}
		if branch != nil && branch.Anchor == 0 && branch.After == 0 {
			continue
		}

		note.Messages, err = s.readChildrenPage(ctx, viewerID, note, tree, depth+1)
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
