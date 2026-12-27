package service

import (
	"context"
	"fmt"

	"github.com/bd878/gallery/server/api/messages"
	"github.com/bd878/gallery/server/messages/internal/controller"
	"github.com/bd878/gallery/server/messages/pkg/model"
	users "github.com/bd878/gallery/server/users/pkg/model"
)

const maxTreeDepth = 256

type treeRequest struct {
	open        map[int64]*model.IDLimitOffset
	highlighted map[int64]bool
}

func (s MessagesController) ReadTree(ctx context.Context, userID, highlightID int64, highlightName string,
	rootID int64, rootName string, limit, offset int32, privateMessage *bool, pairs []*model.IDLimitOffset) (*model.MessagesList, error) {

	if limit < 0 || offset < 0 {
		return nil, controller.ErrInvalidTreePage
	}

	tree := &treeRequest{
		open:        make(map[int64]*model.IDLimitOffset, len(pairs)),
		highlighted: make(map[int64]bool),
	}

	for _, pair := range pairs {
		if pair == nil || pair.Limit < 0 || pair.Offset < 0 {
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

		for _, id := range path {
			tree.highlighted[id] = true
		}
	}

	return s.readChildren(ctx, userID, userID, rootID, rootName, limit, offset, privateMessage, tree)
}

func (s MessagesController) ReadChildren(ctx context.Context, viewerID, ownerID, parentID int64, limit, offset int32) (*model.MessagesList, error) {
	return s.readChildren(ctx, viewerID, ownerID, parentID, "", limit, offset, nil, nil)
}

func (s MessagesController) readChildren(ctx context.Context, viewerID, ownerID, parentID int64, name string,
	limit, offset int32, private *bool, tree *treeRequest) (*model.MessagesList, error) {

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
			return nil, controller.ErrPrivateThread
		}
	}

	count, err := s.countChildren(ctx, viewerID, parent, private)
	if err != nil {
		return nil, err
	}

	parent.Count = count

	return s.readChildrenPage(ctx, viewerID, parent, limit, offset, private, tree, 0)
}

func ownsMessage(viewerID int64, message *model.Message) bool {
	return viewerID == message.UserID && viewerID != users.PublicUserID
}

func (s MessagesController) countChildren(ctx context.Context, viewerID int64, parent *model.Message, private *bool) (int32, error) {
	res, err := s.client.CountChildren(ctx, &messages.CountChildrenRequest{
		ViewerId: viewerID,
		OwnerId:  parent.UserID,
		ParentId: parent.ID,
		Private:  private,
	})
	if err != nil {
		return 0, err
	}

	return res.Count, nil
}

func (s MessagesController) readChildrenPage(ctx context.Context, viewerID int64, parent *model.Message,
	limit, offset int32, private *bool, tree *treeRequest, depth int) (*model.MessagesList, error) {

	if depth > maxTreeDepth {
		return nil, controller.ErrTreeTooDeep
	}

	page, err := s.client.ListChildren(ctx, &messages.ListChildrenRequest{
		ViewerId: viewerID,
		OwnerId:  parent.UserID,
		ParentId: parent.ID,
		Limit:    limit,
		Offset:   offset,
		Private:  private,
	})
	if err != nil {
		return nil, err
	}

	list := &model.MessagesList{
		Messages:    make([]*model.Message, 0, len(page.Messages)),
		Name:        parent.Name,
		ID:          parent.ID,
		IsLastPage:  page.IsLastPage,
		IsFirstPage: offset == 0,
		Total:       parent.Count,
		Offset:      offset,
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
	for _, note := range list.Messages {
		note.Thread = childListIdentity(viewerID, note)
		if tree == nil {
			continue
		}

		note.Highlight = tree.highlighted[note.ID]
		pair, open := tree.open[note.ID]
		if !open || (note.ChildrenPrivate && !ownsMessage(viewerID, note)) {
			continue
		}

		// Each requested branch can be expanded only once.
		delete(tree.open, note.ID)

		note.Messages, err = s.readChildrenPage(ctx, viewerID, note, pair.Limit, pair.Offset, private, tree, depth+1)
		if err != nil {
			return nil, fmt.Errorf("read children of note %d: %w", note.ID, err)
		}
	}

	return list, nil
}

func childListIdentity(viewerID int64, note *model.Message) *model.Identity {
	if note.ChildrenPrivate && !ownsMessage(viewerID, note) {
		return &model.Identity{Private: true}
	}

	return &model.Identity{ID: note.ID, Name: note.Name, Title: note.Title, Private: note.ChildrenPrivate}
}

func (s MessagesController) resolvePath(ctx context.Context, viewerID, id int64) ([]int64, error) {
	res, err := s.client.ResolvePath(ctx, &messages.ResolvePathRequest{ViewerId: viewerID, Id: id})
	if err != nil {
		return nil, err
	}

	return res.Ids, nil
}
