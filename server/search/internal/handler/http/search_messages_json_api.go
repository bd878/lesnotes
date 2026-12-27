package http

import (
	"encoding/json"
	"net/http"

	middleware "github.com/bd878/gallery/server/internal/middleware/http"
	"github.com/bd878/gallery/server/internal/response"
	server "github.com/bd878/gallery/server/pkg/model"
	searchmodel "github.com/bd878/gallery/server/search/pkg/model"
	usersmodel "github.com/bd878/gallery/server/users/pkg/model"
)

func (h *Handler) SearchMessagesJsonAPI(w http.ResponseWriter, req *http.Request) (err error) {
	user, ok := req.Context().Value(middleware.UserContextKey{}).(*usersmodel.User)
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

	request := searchmodel.SearchMessagesRequest{Public: -1}
	if err := json.Unmarshal(data, &request); err != nil {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    searchmodel.CodeNoRequest,
			Explain: "failed to parse search request",
		})

		return err
	}

	return h.searchMessages(req.Context(), w, user.ID, request.Query, request.ParentID, request.Name, int32(request.Public))
}
