package http

import (
	"context"
	"fmt"
	"net/http"
	"strconv"

	middleware "github.com/bd878/gallery/server/internal/middleware/http"
	"github.com/bd878/gallery/server/internal/response"
	server "github.com/bd878/gallery/server/pkg/model"
	searchmodel "github.com/bd878/gallery/server/search/pkg/model"
	usersmodel "github.com/bd878/gallery/server/users/pkg/model"
)

func (h *Handler) SearchMessages(w http.ResponseWriter, req *http.Request) (err error) {
	var (
		query    string
		parentID int64
		public   int32
	)

	user, ok := req.Context().Value(middleware.UserContextKey{}).(*usersmodel.User)
	if !ok {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeNoUser,
			Explain: "user required",
		})

		return
	}

	values := req.URL.Query()

	if values.Has("query") {
		query = values.Get("query")
	} else {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    searchmodel.CodeNoQuery,
			Explain: "no query",
		})

		return
	}

	if values.Has("parent_id") {
		id, err := strconv.Atoi(values.Get("parent_id"))
		if err != nil {
			response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
				Code:    server.CodeWrongQuery,
				Explain: fmt.Sprintf("wrong \"%s\" query param", "parent_id"),
			})

			return err
		}

		parentID = int64(id)
	}

	if values.Has("public") {
		value, err := strconv.Atoi(values.Get("public"))
		if err != nil {
			response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
				Code:    server.CodeWrongQuery,
				Explain: fmt.Sprintf("wrong \"%s\" query param", "public"),
			})

			return err
		}

		public = int32(value)
	} else {
		public = -1
	}

	return h.searchMessages(req.Context(), w, user.ID, query, parentID, "", public)
}

func (h *Handler) searchMessages(ctx context.Context, w http.ResponseWriter, userID int64, query string, parentID int64, name string, public int32) (err error) {
	list, err := h.controller.SearchMessages(ctx, userID, query, parentID, name, public)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, server.ErrorCode{
			Code:    server.CodeWrongFormat,
			Explain: "failed to search messages",
		})

		return err
	}

	return response.WriteOK(w, searchmodel.SearchMessagesResponse{
		Messages: list,
		Count:    int32(len(list)),
	})
}
