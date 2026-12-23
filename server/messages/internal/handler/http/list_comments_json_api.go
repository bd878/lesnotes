package http

import (
	"encoding/json"
	"net/http"

	middleware "github.com/bd878/gallery/server/internal/middleware/http"
	"github.com/bd878/gallery/server/internal/response"
	"github.com/bd878/gallery/server/messages/pkg/model"
	server "github.com/bd878/gallery/server/pkg/model"
	users "github.com/bd878/gallery/server/users/pkg/model"
)

func (h *Handler) ListCommentsJsonAPI(w http.ResponseWriter, req *http.Request) (err error) {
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

	var request model.ListCommentsRequest
	if err = json.Unmarshal(data, &request); err != nil {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeWrongFormat,
			Explain: "failed to parse request",
		})

		return
	}

	list, err := h.commentsController.ListComments(req.Context(), &user.ID, request.MessageID, request.Name,
		request.Limit, request.Offset, request.Asc)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, server.ErrorCode{
			Code:    model.CodeReadFailed,
			Explain: "failed to list comment",
		})

		return err
	}

	return response.WriteOK(w, model.ListCommentsResponse{
		Comments:    list.Comments,
		IsLastPage:  list.IsLastPage,
		IsFirstPage: list.IsFirstPage,
		Total:       list.Total,
		Count:       list.Count,
		Offset:      list.Offset,
	})
}
