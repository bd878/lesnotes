package http

import (
	"log/slog"
	"net/http"
	"strconv"

	files "github.com/bd878/gallery/server/files/pkg/model"
	middleware "github.com/bd878/gallery/server/internal/middleware/http"
	"github.com/bd878/gallery/server/internal/response"
	server "github.com/bd878/gallery/server/pkg/model"
	users "github.com/bd878/gallery/server/users/pkg/model"
)

func (h *Handler) DownloadFile(w http.ResponseWriter, req *http.Request) (err error) {
	var (
		fileID   int64
		isPublic bool
	)

	values := req.URL.Query()

	if values.Has("id") {
		value, err := strconv.Atoi(values.Get("id"))
		if err != nil {
			response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
				Code:    server.CodeWrongQuery,
				Explain: "wrong id param",
			})

			return err
		}
		fileID = int64(value)
	} else {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeNoID,
			Explain: "id is empty",
		})

		return
	}

	user, ok := req.Context().Value(middleware.UserContextKey{}).(*users.User)
	if !ok {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeNoUser,
			Explain: "user required",
		})

		return
	}

	if user.ID == users.PublicUserID {
		isPublic = true
	}

	file, stream, err := h.controller.ReadFileStream(req.Context(), fileID, "", isPublic)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, server.ErrorCode{
			Code:    files.CodeReadFailed,
			Explain: "failed to read file",
		})

		return err
	}

	slog.Info("downloading file", "name", file.Name)

	return writeFile(w, file, stream, "attachment")
}
