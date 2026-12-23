package service

import (
	"context"
	"fmt"

	"github.com/bd878/gallery/server/api/messages"
	"github.com/bd878/gallery/server/messages/internal/controller"
	"github.com/bd878/gallery/server/messages/pkg/model"
	threadsmodel "github.com/bd878/gallery/server/threads/pkg/model"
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
		path, err := s.threads.ResolvePath(ctx, userID, highlightID)
		if err != nil {
			return nil, err
		}

		for _, step := range path {
			tree.highlighted[step.Id] = true
		}
	}

	return s.readThreadMessages(ctx, userID, rootID, rootName, limit, offset, privateMessage, tree)
}

func (s MessagesController) ReadThreadMessages(ctx context.Context, userID, threadID int64, threadName string,
	limit, offset int32, ascending bool, privateMessage *bool) (*model.MessagesList, error) {

	return s.readThreadMessages(ctx, userID, threadID, threadName, limit, offset, privateMessage, nil)
}

func (s MessagesController) readThreadMessages(ctx context.Context, viewerID, threadID int64, threadName string,
	limit, offset int32, privateMessage *bool, tree *treeRequest) (*model.MessagesList, error) {

	parent := &threadsmodel.Thread{UserID: viewerID}
	if threadName != "" || threadID != 0 {
		thread, err := s.threads.ReadThread(ctx, viewerID, threadID, threadName)
		if err != nil {
			return nil, err
		}

		parent = thread
	}

	// The owner scopes the sibling list. The viewer determines which notes are readable.
	if viewerID != parent.UserID || viewerID == users.PublicUserID {
		if parent.Private {
			return nil, controller.ErrPrivateThread
		}

		public := false
		privateMessage = &public
	}

	if parent.ID == 0 || privateMessage != nil {
		total, err := s.threads.CountMessages(ctx, parent.ID, parent.UserID, privateMessage)
		if err != nil {
			return nil, err
		}

		parent.Count = total
	}

	return s.readThreadPage(ctx, viewerID, parent, limit, offset, privateMessage, tree, 0)
}

func (s MessagesController) readThreadPage(ctx context.Context, viewerID int64, parent *threadsmodel.Thread,
	limit, offset int32, privateMessage *bool, tree *treeRequest, depth int) (*model.MessagesList, error) {

	if depth > maxTreeDepth {
		return nil, controller.ErrTreeTooDeep
	}

	page, last, err := s.threads.ListMessages(ctx, parent.UserID, parent.ID, limit, offset, privateMessage)
	if err != nil {
		return nil, err
	}

	list := &model.MessagesList{
		Messages:    make([]*model.Message, 0, len(page)),
		Name:        parent.Name,
		ID:          parent.ID,
		IsLastPage:  last,
		IsFirstPage: offset == 0,
		Total:       parent.Count,
		Offset:      offset,
	}

	if len(page) == 0 {
		return list, nil
	}

	ids := make([]int64, 0, len(page))
	for _, thread := range page {
		ids = append(ids, thread.ID)
	}

	var notes []*model.Message
	if tree == nil {
		notes, err = s.ReadBatchMessages(ctx, viewerID, ids)
	} else {
		notes, err = s.ReadTreeMessages(ctx, viewerID, ids)
	}

	if err != nil {
		return nil, err
	}

	// Messages and threads are updated independently. A missing note must not
	// shift its count or thread details onto the next note in the page.
	byID := make(map[int64]*model.Message, len(notes))
	for _, note := range notes {
		byID[note.ID] = note
	}

	for _, thread := range page {
		note := byID[thread.ID]
		if note == nil || note.UserID != parent.UserID || (privateMessage != nil && note.Private != *privateMessage) {
			continue
		}

		list.Messages = append(list.Messages, note)

		if tree != nil {
			note.Highlight = tree.highlighted[note.ID]
		}

		if thread.Private && (viewerID != thread.UserID || viewerID == users.PublicUserID) {
			note.Thread = &model.Identity{Private: true}
			continue
		}

		note.Count = thread.Count
		note.Thread = &model.Identity{
			ID:      thread.ID,
			Title:   thread.Title,
			Private: thread.Private,
			Name:    thread.Name,
		}

		if tree == nil {
			continue
		}

		pair, open := tree.open[note.ID]
		if !open {
			continue
		}

		// Each requested branch can be expanded only once.
		delete(tree.open, note.ID)

		note.Messages, err = s.readThreadPage(ctx, viewerID, thread, pair.Limit, pair.Offset, privateMessage, tree, depth+1)
		if err != nil {
			return nil, fmt.Errorf("read children of note %d: %w", note.ID, err)
		}
	}

	list.Count = int32(len(list.Messages))

	return list, nil
}

func (s MessagesController) ReadTreeMessages(ctx context.Context, viewerID int64, ids []int64) ([]*model.Message, error) {
	res, err := s.client.ReadTreeMessages(ctx, &messages.ReadTreeMessagesRequest{
		UserId: viewerID,
		Ids:    ids,
	})
	if err != nil {
		return nil, err
	}

	return model.MapMessagesFromProto(model.TreeMessageFromProto, res.Messages), nil
}
