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
	users "github.com/bd878/gallery/server/users/pkg/model"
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

func (s MessagesController) RestoreMessage(ctx context.Context, id, userID int64) (err error) {
	slog.Debug("restore message", slog.Int64("id", id), slog.Int64("user_id", userID))

	cmd, err := proto.Marshal(&messages.RestoreCommand{
		Id:     id,
		UserId: userID,
	})
	if err != nil {
		return err
	}

	_, err = s.client.Apply(ctx, &api.Command{
		ReqType:  int32(machine.RestoreMessageRequest),
		Cmd:      cmd,
		Duration: "10s",
	})

	if err != nil {
		return err
	}

	// Deleting a parent can change the saved parent of an already deleted note.
	res, err := s.client.ReadMessage(ctx, &messages.ReadMessageRequest{
		Id:      id,
		UserIds: []int64{userID},
	})
	if err != nil {
		return err
	}

	m := res.Message
	if m == nil || m.UserId != userID {
		return status.Error(codes.NotFound, "restored message not found")
	}

	event := domain.RestoreMessage(&domain.MessageRestored{
		ID:              m.Id,
		UserID:          m.UserId,
		ParentID:        m.ParentId,
		ChildrenPrivate: m.ChildrenPrivate,
		Name:            m.Name,
		Title:           m.Title,
		Text:            m.Text,
		Private:         m.Private,
		CreatedAt:       m.CreatedAt,
		UpdatedAt:       m.UpdatedAt,
	})

	return s.publisher.Publish(ctx, event)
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

	updatedAt := time.Now().UTC().Format(time.RFC3339)

	event, err := domain.UpdateMessage(id, text, title, fileIDs, userID, name, updatedAt)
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

// Read messages by given ids
func (s MessagesController) ReadBatchMessages(ctx context.Context, userID int64, ids []int64) (list []*model.Message, err error) {
	slog.Debug("read batch messages", slog.Int64("user_id", userID), slog.String("ids", fmt.Sprintf("%v", ids)))

	res, err := s.client.ReadBatchMessages(ctx, &messages.ReadBatchMessagesRequest{
		UserId: userID,
		Ids:    ids,
	})
	if err != nil {
		if status, ok := status.FromError(err); ok {
			// here it fails : context canceled while waiting for connections to become ready
			slog.Error("read batch messages", slog.String("rpc error", status.Message()))
		} else {
			slog.Error("read batch messages", slog.Any("non-rpc error", err))
		}
		return nil, err
	}

	for _, message := range res.Messages {
		message.Files, err = s.filesGateway.ReadMessageFiles(ctx, message.Id, []int64{userID, message.UserId})
		if err != nil {
			return
		}
	}

	list = model.MapMessagesFromProto(model.MessageFromProto, res.Messages)

	return
}

// read all messages not concerning thread
func (s MessagesController) ReadMessages(ctx context.Context, userID int64, limit, offset int32, ascending bool) (list *model.MessagesList, err error) {
	slog.Debug("read messages", slog.Int64("user_id", userID), slog.Int("limit", int(limit)), slog.Int("offset", int(offset)), slog.Bool("ascending", ascending))

	res, err := s.client.ReadMessages(ctx, &messages.ReadMessagesRequest{
		UserId: userID,
		Limit:  limit,
		Offset: offset,
		Asc:    ascending,
	})
	if err != nil {
		return nil, err
	}

	for _, message := range res.Messages {
		message.Files, err = s.filesGateway.ReadMessageFiles(ctx, message.Id, []int64{userID, message.UserId})
		if err != nil {
			return
		}
	}

	list = &model.MessagesList{
		Messages:    model.MapMessagesFromProto(model.MessageFromProto, res.Messages),
		IsLastPage:  res.IsLastPage,
		IsFirstPage: offset == 0,
		Offset:      offset,
		Count:       int32(len(res.Messages)),
	}

	return
}

func (s MessagesController) ReadMessage(ctx context.Context, id int64, name string, userID int64, publicOnly bool) (message *model.Message, err error) {
	slog.Debug("read message",
		slog.Int64("id", id),
		slog.String("name", name),
		slog.Int64("user_id", userID),
		slog.Bool("public_only", publicOnly),
	)

	userIDs := []int64{userID, users.PublicUserID}
	res, err := s.client.ReadMessage(ctx, &messages.ReadMessageRequest{
		Id:      id,
		UserIds: userIDs,
		Name:    name,
	})
	if err != nil {
		return nil, err
	}

	res.Message.Files, err = s.filesGateway.ReadMessageFiles(ctx, res.Message.Id, append(userIDs, res.Message.UserId))
	if err != nil {
		return
	}

	message = model.MessageFromProto(res.Message)

	viewerID := userID
	if publicOnly {
		viewerID = users.PublicUserID
	}

	message.Count, err = s.countChildren(ctx, viewerID, message)
	if err != nil {
		return nil, err
	}

	message.ParentMessage = &model.Identity{Private: true}
	if message.ParentID == 0 {
		return message, nil
	}

	parent, err := s.client.ReadMessage(ctx, &messages.ReadMessageRequest{
		Id:      message.ParentID,
		UserIds: []int64{viewerID},
	})
	if status.Code(err) == codes.NotFound {
		return message, nil
	}
	if err != nil {
		return nil, err
	}

	p := parent.Message
	if p.UserId != message.UserID || (!ownsMessage(viewerID, message) && (p.Private || p.ChildrenPrivate)) {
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

	path, err = s.ReadBatchMessages(ctx, userID, ids)
	if err != nil {
		return nil, 0, err
	}

	// The path starts at the selected message and stops at the first hidden ancestor.
	if len(path) > 1 && path[0].ID == id && path[0].ParentID == path[1].ID {
		parentID = path[1].ID
	}

	return path, parentID, nil
}
