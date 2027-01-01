package service

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"

	"github.com/bd878/gallery/server/api"
	"github.com/bd878/gallery/server/api/files"
	"github.com/bd878/gallery/server/api/messages"
	"github.com/bd878/gallery/server/db/messages/pkg/machine"
	"github.com/bd878/gallery/server/internal/ddd"
	"github.com/bd878/gallery/server/internal/di"
	"github.com/bd878/gallery/server/messages/internal/domain"
	"github.com/bd878/gallery/server/messages/pkg/model"
)

type FilesGateway interface {
	ReadMessageFiles(ctx context.Context, id int64, userIDs []int64) (list []*files.File, err error)
}

type MessagesController struct {
	client        messages.MessagesClient
	filesGateway  FilesGateway
	messagesSaved prometheus.Counter
	publisher     ddd.EventPublisher[ddd.Event]
}

func NewMessagesController(container di.Container, publisher ddd.EventPublisher[ddd.Event], filesGateway FilesGateway, messagesSaved prometheus.Counter) MessagesController {
	client := container.Get("messagesClient").(messages.MessagesClient)

	return MessagesController{
		client:        client,
		filesGateway:  filesGateway,
		publisher:     publisher,
		messagesSaved: messagesSaved,
	}
}

func (s MessagesController) SaveMessage(ctx context.Context, id int64, text, title string, fileIDs []int64, parentID int64, userID int64, private bool, name string) (message *model.Message, err error) {
	slog.Debug("save message",
		slog.Int64("id", id),
		slog.String("text", text),
		slog.String("title", title),
		slog.String("file_ids", fmt.Sprintf("%v", fileIDs)),
		slog.Int64("parent_id", parentID),
		slog.Int64("user_id", userID),
		slog.Bool("private", private),
		slog.String("name", name),
	)

	createdAt := time.Now().UTC().Format(time.RFC3339)
	updatedAt := time.Now().UTC().Format(time.RFC3339)

	// A new child list starts private, even for a public message.
	const childrenPrivate = true

	cmd, err := proto.Marshal(&messages.AppendCommand{
		Id:              id,
		Text:            text,
		Title:           title,
		FileIds:         fileIDs,
		UserId:          userID,
		ParentId:        parentID,
		ChildrenPrivate: childrenPrivate,
		Private:         private,
		Name:            name,
		CreatedAt:       createdAt,
		UpdatedAt:       updatedAt,
	})
	if err != nil {
		return nil, err
	}

	// save in outbox first in a transaction
	event, err := domain.CreateMessage(id, parentID, text, title, fileIDs, userID, private, childrenPrivate, name, createdAt, updatedAt)
	if err != nil {
		return nil, err
	}

	err = s.publisher.Publish(ctx, event)
	if err != nil {
		return nil, err
	}

	_, err = s.client.Apply(ctx, &api.Command{
		ReqType:  int32(machine.AppendRequest),
		Cmd:      cmd,
		Duration: "10s",
	})
	if err != nil {
		return
	}

	message = &model.Message{
		ID:              id,
		Text:            text,
		Title:           title,
		Name:            name,
		FileIDs:         fileIDs,
		UserID:          userID,
		ParentID:        parentID,
		ChildrenPrivate: childrenPrivate,
		Private:         private,
	}

	s.messagesSaved.Inc()

	return
}

func (s MessagesController) DeleteUserMessages(ctx context.Context, userID int64) (err error) {
	slog.Debug("delete user messages", slog.Int64("user_id", userID))

	cmd, err := proto.Marshal(&messages.DeleteUserMessagesCommand{
		UserId: userID,
	})
	if err != nil {
		return err
	}

	_, err = s.client.Apply(ctx, &api.Command{
		ReqType:  int32(machine.DeleteUserMessagesRequest),
		Cmd:      cmd,
		Duration: "10s",
	})

	return
}

func (s MessagesController) DeleteMessages(ctx context.Context, ids []int64, userID int64) (err error) {
	slog.Debug("delete messages", slog.String("ids", fmt.Sprintf("%v", ids)), slog.Int64("user_id", userID))

	for _, id := range ids {

		event, err := domain.DeleteMessage(id, userID)
		if err != nil {
			return err
		}

		err = s.publisher.Publish(ctx, event)
		if err != nil {
			return err
		}

		cmd, err := proto.Marshal(&messages.DeleteCommand{
			Id:     id,
			UserId: userID,
		})
		if err != nil {
			return err
		}

		_, err = s.client.Apply(ctx, &api.Command{
			ReqType:  int32(machine.DeleteRequest),
			Cmd:      cmd,
			Duration: "10s",
		})
		if err != nil {
			return err
		}

	}

	return
}

func (s MessagesController) PublishMessages(ctx context.Context, ids []int64, userID int64) (err error) {
	slog.Debug("publish messages", slog.String("ids", fmt.Sprintf("%v", ids)), slog.Int64("user_id", userID))

	updatedAt := time.Now().UTC().Format(time.RFC3339)

	event, err := domain.PublishMessages(userID, ids, updatedAt)
	if err != nil {
		return err
	}

	err = s.publisher.Publish(ctx, event)
	if err != nil {
		return err
	}

	cmd, err := proto.Marshal(&messages.PublishCommand{
		Ids:       ids,
		UserId:    userID,
		UpdatedAt: updatedAt,
	})
	if err != nil {
		return err
	}

	_, err = s.client.Apply(ctx, &api.Command{
		ReqType:  int32(machine.PublishRequest),
		Cmd:      cmd,
		Duration: "10s",
	})

	return
}

func (s MessagesController) PrivateMessages(ctx context.Context, ids []int64, userID int64) (err error) {
	slog.Debug("private messages", slog.String("ids", fmt.Sprintf("%v", ids)), slog.Int64("user_id", userID))

	updatedAt := time.Now().UTC().Format(time.RFC3339)

	event, err := domain.PrivateMessages(userID, ids, updatedAt)
	if err != nil {
		return err
	}

	err = s.publisher.Publish(ctx, event)
	if err != nil {
		return err
	}

	cmd, err := proto.Marshal(&messages.PrivateCommand{
		Ids:       ids,
		UserId:    userID,
		UpdatedAt: updatedAt,
	})
	if err != nil {
		return err
	}

	_, err = s.client.Apply(ctx, &api.Command{
		ReqType:  int32(machine.PrivateRequest),
		Cmd:      cmd,
		Duration: "10s",
	})

	return
}

func (s MessagesController) UpdateMessage(ctx context.Context, id int64, text, title, name *string, fileIDs []int64, userID int64) (err error) {

	logValues := []any{slog.Int64("id", id), slog.Int64("user_id", userID)}
	if text != nil {
		logValues = append(logValues, slog.String("text", *text))
	}
	if title != nil {
		logValues = append(logValues, slog.String("title", *title))
	}
	if name != nil {
		logValues = append(logValues, slog.String("name", *name))
	}
	logValues = append(logValues, slog.String("file_ids", fmt.Sprintf("%v", fileIDs)))
	slog.Debug("update message", logValues...)

	var private *bool
	if len(fileIDs) > 0 {
		resp, err := s.client.ReadMessage(ctx, &messages.ReadMessageRequest{
			Id:      id,
			UserIds: []int64{userID},
		})
		if err != nil {
			return err
		}

		if resp.Message == nil || resp.Message.UserId != userID {
			return status.Error(codes.PermissionDenied, "you do not own the message")
		}

		private = &resp.Message.Private
	}

	updatedAt := time.Now().UTC().Format(time.RFC3339)

	event, err := domain.UpdateMessage(id, text, title, fileIDs, userID, name, private, updatedAt)
	if err != nil {
		return err
	}

	err = s.publisher.Publish(ctx, event)
	if err != nil {
		return err
	}

	cmd, err := proto.Marshal(&messages.UpdateCommand{
		Id:        id,
		UserId:    userID,
		FileIds:   fileIDs,
		Text:      text,
		Name:      name,
		Title:     title,
		UpdatedAt: updatedAt,
	})
	if err != nil {
		return err
	}

	_, err = s.client.Apply(ctx, &api.Command{
		ReqType:  int32(machine.UpdateRequest),
		Cmd:      cmd,
		Duration: "10s",
	})

	return
}

func (s MessagesController) ReorderMessage(ctx context.Context, userID, id, parentID, nextID, prevID int64) error {
	if parentID == -1 {
		siblingID := nextID
		if siblingID == 0 {
			siblingID = prevID
		}

		sibling, err := s.client.ReadMessage(ctx, &messages.ReadMessageRequest{
			Id:      siblingID,
			UserIds: []int64{userID},
		})
		if err != nil {
			return err
		}

		if sibling.Message == nil {
			return status.Error(codes.NotFound, "sibling not found")
		}

		if sibling.Message.UserId != userID {
			return status.Error(codes.PermissionDenied, "you do not own the sibling message")
		}

		parentID = sibling.Message.ParentId
	}

	// The next sibling follows the moved message, so place the message before it.
	updatedAt := time.Now().UTC().Format(time.RFC3339)
	cmd, err := proto.Marshal(&messages.ReorderCommand{
		Id:        id,
		UserId:    userID,
		ParentId:  parentID,
		BeforeId:  nextID,
		AfterId:   prevID,
		UpdatedAt: updatedAt,
	})
	if err != nil {
		return err
	}

	_, err = s.client.Apply(ctx, &api.Command{
		ReqType:  int32(machine.ReorderRequest),
		Cmd:      cmd,
		Duration: "10s",
	})
	if err != nil {
		return err
	}

	return s.publisher.Publish(ctx, domain.ChangeMessageParent(id, userID, parentID, updatedAt))
}

func (s MessagesController) ReadMessage(ctx context.Context, id int64, name string, userID int64) (message *model.Message, err error) {
	slog.Debug("read message",
		slog.Int64("id", id),
		slog.String("name", name),
		slog.Int64("user_id", userID),
	)

	res, err := s.client.ReadMessage(ctx, &messages.ReadMessageRequest{
		Id:      id,
		UserIds: []int64{userID},
		Name:    name,
	})
	if err != nil {
		return nil, err
	}

	res.Message.Files, err = s.filesGateway.ReadMessageFiles(ctx, res.Message.Id, []int64{userID, res.Message.UserId})
	if err != nil {
		return
	}

	message = model.MessageFromProto(res.Message)

	message.Count, err = s.countChildren(ctx, userID, message)
	if err != nil {
		return nil, err
	}

	message.ParentMessage = &model.Identity{Private: true}
	if message.ParentID == 0 {
		return message, nil
	}

	parent, err := s.client.ReadMessage(ctx, &messages.ReadMessageRequest{
		Id:      message.ParentID,
		UserIds: []int64{userID},
	})
	if status.Code(err) == codes.NotFound {
		return message, nil
	}
	if err != nil {
		return nil, err
	}

	p := parent.Message
	if p.UserId != message.UserID || (!ownsMessage(userID, message) && (p.Private || p.ChildrenPrivate)) {
		return message, nil
	}

	message.ParentMessage = &model.Identity{ID: p.Id, Title: p.Title, Name: p.Name, Private: p.Private}

	return message, nil
}

func (s MessagesController) ReadMessageIDByName(ctx context.Context, userID int64, name string) (int64, error) {
	res, err := s.client.ReadMessageIDByName(ctx, &messages.ReadMessageIDByNameRequest{
		Name:    name,
		UserIds: []int64{userID},
	})
	if err != nil {
		return 0, err
	}

	return res.GetId(), nil
}

func (s MessagesController) ReadPath(ctx context.Context, userID, id int64, name string) (path []*model.Message, parentID int64, err error) {
	slog.Debug("read path", slog.Int64("user_id", userID), slog.Int64("id", id), slog.String("name", name))

	if name != "" && id == 0 {
		id, err = s.ReadMessageIDByName(ctx, userID, name)
		if err != nil {
			return nil, 0, err
		}
	}

	ids, err := s.resolvePath(ctx, userID, id)
	if err != nil {
		return nil, 0, err
	}

	if len(ids) == 0 {
		return []*model.Message{}, 0, nil
	}

	res, err := s.client.ReadTreeMessages(ctx, &messages.ReadTreeMessagesRequest{
		UserId: userID,
		Ids:    ids,
	})
	if err != nil {
		return nil, 0, err
	}

	// ReadTreeMessages does not guarantee the order returned by ResolvePath.
	byID := make(map[int64]*messages.TreeMessage, len(res.Messages))
	for _, message := range res.Messages {
		byID[message.Id] = message
	}

	path = make([]*model.Message, 0, len(ids))
	for _, messageID := range ids {
		message := byID[messageID]
		if message == nil {
			break
		}

		// Stop if an ancestor moved or became inaccessible between reads.
		note := model.TreeMessageFromProto(message)
		if !ownsMessage(userID, note) && (note.Private || (len(path) > 0 && note.ChildrenPrivate)) {
			break
		}

		if len(path) > 0 {
			child := path[len(path)-1]
			if child.ParentID != note.ID || child.UserID != note.UserID {
				break
			}
		}

		path = append(path, note)
	}

	if len(path) > 1 {
		parentID = path[1].ID
	}

	return path, parentID, nil
}
