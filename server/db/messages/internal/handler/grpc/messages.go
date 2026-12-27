package grpc

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/bd878/gallery/server/api"
	"github.com/bd878/gallery/server/api/messages"
	"github.com/bd878/gallery/server/db/messages/internal/controller"
	"github.com/bd878/gallery/server/db/messages/pkg/machine"
)

type MessagesController interface {
	Apply(ctx context.Context, reqType machine.RequestType, cmd []byte, duration time.Duration) (err error)
	ReadMessage(ctx context.Context, id int64, name string, userIDs []int64) (message *messages.Message, err error)
	ReadMessageIDByName(ctx context.Context, userIDs []int64, name string) (int64, error)
	ReadMessages(ctx context.Context, userID int64, limit, offset int32, ascending bool) (messages []*messages.Message, isLastPage bool, err error)
	ReadBatchMessages(ctx context.Context, userID int64, ids []int64) (messages []*messages.Message, err error)
	ReadTreeMessages(ctx context.Context, userID int64, ids []int64) ([]*messages.TreeMessage, error)
	ListChildren(ctx context.Context, viewerID, ownerID, parentID int64, limit, offset int32, private *bool) ([]*messages.TreeMessage, bool, error)
	CountChildren(ctx context.Context, viewerID, ownerID, parentID int64, private *bool) (int32, error)
	ResolvePath(ctx context.Context, viewerID, id int64) ([]int64, error)
	GetServers(ctx context.Context) (servers []*api.Server, err error)
}

type MessagesHandler struct {
	messages.UnimplementedMessagesServer
	api.UnimplementedDistributedServer
	controller MessagesController
}

func NewMessagesHandler(ctrl MessagesController) *MessagesHandler {
	handler := &MessagesHandler{controller: ctrl}

	return handler
}

func (h *MessagesHandler) Apply(ctx context.Context, req *api.Command) (resp *api.CommandResponse, err error) {
	duration, err := time.ParseDuration(req.Duration)
	if err != nil {
		return nil, err
	}

	reqType := machine.RequestType(req.ReqType)
	err = h.controller.Apply(ctx, reqType, req.Cmd, duration)
	if reqType == machine.ReorderRequest {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, status.Error(codes.NotFound, "message or sibling not found")
		}
	}

	resp = &api.CommandResponse{}

	return
}

func (h *MessagesHandler) ReadBatchMessages(ctx context.Context, req *messages.ReadBatchMessagesRequest) (resp *messages.ReadBatchMessagesResponse, err error) {
	list, err := h.controller.ReadBatchMessages(ctx, req.UserId, req.Ids)
	if err != nil {
		return nil, err
	}

	resp = &messages.ReadBatchMessagesResponse{
		Messages: list,
	}

	return
}

func (h *MessagesHandler) ReadTreeMessages(ctx context.Context, req *messages.ReadTreeMessagesRequest) (*messages.ReadTreeMessagesResponse, error) {
	list, err := h.controller.ReadTreeMessages(ctx, req.UserId, req.Ids)
	if err != nil {
		return nil, err
	}

	return &messages.ReadTreeMessagesResponse{Messages: list}, nil
}

func (h *MessagesHandler) ReadMessages(ctx context.Context, req *messages.ReadMessagesRequest) (resp *messages.ReadMessagesResponse, err error) {
	list, isLastPage, err := h.controller.ReadMessages(ctx, req.UserId, req.Limit, req.Offset, req.Asc)
	if err != nil {
		return nil, err
	}

	resp = &messages.ReadMessagesResponse{
		Messages:   list,
		IsLastPage: isLastPage,
	}

	return
}

func (h *MessagesHandler) GetServers(ctx context.Context, _ *api.GetServersRequest) (resp *api.GetServersResponse, err error) {
	servers, err := h.controller.GetServers(ctx)
	if err != nil {
		return nil, err
	}

	resp = &api.GetServersResponse{
		Servers: servers,
	}

	return
}

func (h *MessagesHandler) ReadMessage(ctx context.Context, req *messages.ReadMessageRequest) (resp *messages.ReadMessageResponse, err error) {
	message, err := h.controller.ReadMessage(ctx, req.Id, req.Name, req.UserIds)
	if err != nil {
		if errors.Is(err, controller.ErrMessageIsRoot) {
			return &messages.ReadMessageResponse{IsRoot: true}, nil
		}

		if errors.Is(err, sql.ErrNoRows) {
			return nil, status.Error(codes.NotFound, "message not found")
		}

		return nil, err
	}

	return &messages.ReadMessageResponse{Message: message}, nil
}

func (h *MessagesHandler) ReadMessageIDByName(ctx context.Context, req *messages.ReadMessageIDByNameRequest) (*messages.ReadMessageIDByNameResponse, error) {
	id, err := h.controller.ReadMessageIDByName(ctx, req.UserIds, req.Name)
	if err != nil {
		return nil, err
	}

	return &messages.ReadMessageIDByNameResponse{Id: id}, nil
}

func (h *MessagesHandler) ListChildren(ctx context.Context, req *messages.ListChildrenRequest) (*messages.ListChildrenResponse, error) {
	list, last, err := h.controller.ListChildren(ctx, req.ViewerId, req.OwnerId, req.ParentId, req.Limit, req.Offset, req.Private)
	if err != nil {
		return nil, err
	}

	return &messages.ListChildrenResponse{Messages: list, IsLastPage: last}, nil
}

func (h *MessagesHandler) CountChildren(ctx context.Context, req *messages.CountChildrenRequest) (*messages.CountChildrenResponse, error) {
	count, err := h.controller.CountChildren(ctx, req.ViewerId, req.OwnerId, req.ParentId, req.Private)
	if err != nil {
		return nil, err
	}

	return &messages.CountChildrenResponse{Count: count}, nil
}

func (h *MessagesHandler) ResolvePath(ctx context.Context, req *messages.ResolvePathRequest) (*messages.ResolvePathResponse, error) {
	ids, err := h.controller.ResolvePath(ctx, req.ViewerId, req.Id)
	if err != nil {
		return nil, err
	}

	return &messages.ResolvePathResponse{Ids: ids}, nil
}
