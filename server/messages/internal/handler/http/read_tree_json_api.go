package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	middleware "github.com/bd878/gallery/server/internal/middleware/http"
	"github.com/bd878/gallery/server/internal/response"
	"github.com/bd878/gallery/server/messages/internal/controller"
	"github.com/bd878/gallery/server/messages/pkg/model"
	server "github.com/bd878/gallery/server/pkg/model"
	users "github.com/bd878/gallery/server/users/pkg/model"
)

func (h *Handler) ReadTreeJsonAPI(w http.ResponseWriter, req *http.Request) (err error) {
	user, ok := req.Context().Value(middleware.UserContextKey{}).(*users.User)
	if !ok {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeNoUser,
			Explain: "user required",
		})

		return
	}

	data, ok := req.Context().Value(middleware.RequestContextKey{}).(json.RawMessage)
	if !ok {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeNoBody,
			Explain: "request required",
		})

		return
	}

	var request model.ReadTreeRequest
	if err = json.Unmarshal(data, &request); err != nil {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeWrongFormat,
			Explain: "failed to parse request",
		})

		return
	}

	tree, err := h.controller.ReadTree(req.Context(), user.ID, request.HighlightID, request.HighlightName, request.MessageID, request.Name,
		request.Limit, request.Offset, request.Leaves)
	if err != nil {
		httpCode, code, explain := http.StatusInternalServerError, model.CodeReadFailed, "failed to read tree"

		switch {
		case errors.Is(err, controller.ErrInvalidTreePage):
			httpCode, code, explain = http.StatusBadRequest, server.CodeWrongQuery, controller.ErrInvalidTreePage.Error()
		case errors.Is(err, controller.ErrTreeTooDeep):
			httpCode, code, explain = http.StatusBadRequest, server.CodeWrongQuery, controller.ErrTreeTooDeep.Error()
		case errors.Is(err, controller.ErrPrivateParent), status.Code(err) == codes.NotFound:
			httpCode, explain = http.StatusNotFound, "parent message not found"
		}

		response.WriteError(w, httpCode, server.ErrorCode{
			Code:    code,
			Explain: explain,
		})

		return
	}

	return response.WriteOK(w, model.ReadTreeResponse{
		List: tree,
	})
}
