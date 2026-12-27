package http

import (
	"encoding/json"
	"net/http"
	"strconv"

	middleware "github.com/bd878/gallery/server/internal/middleware/http"
	"github.com/bd878/gallery/server/internal/response"
	"github.com/bd878/gallery/server/internal/utils"
	messages "github.com/bd878/gallery/server/messages/pkg/model"
	server "github.com/bd878/gallery/server/pkg/model"
	users "github.com/bd878/gallery/server/users/pkg/model"
)

func (h *Handler) SendMessage(w http.ResponseWriter, req *http.Request) (err error) {
	var (
		parentID int64
		fileIDs  []int64
		private  bool
	)

	if err = req.ParseMultipartForm(50 << 20); /* 50 MB */ err != nil {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeNoForm,
			Explain: "failed to parse form",
		})

		return err
	}

	user, ok := req.Context().Value(middleware.UserContextKey{}).(*users.User)
	if !ok {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeNoUser,
			Explain: "user required",
		})

		return
	}

	text := req.PostFormValue("text")
	title := req.PostFormValue("title")

	if req.PostFormValue("file_ids") != "" {
		fileIDs = make([]int64, 0)

		if err = json.Unmarshal([]byte(req.PostFormValue("file_ids")), &fileIDs); err != nil {
			response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
				Code:    messages.CodeWrongFileID,
				Explain: "invalid file_ids",
			})

			return
		}
	}

	if req.PostFormValue("parent") != "" {
		id, err := strconv.Atoi(req.PostFormValue("parent"))
		if err != nil {
			response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
				Code:    messages.CodeWrongParentID,
				Explain: "invalid parent ID",
			})

			return err
		}

		parentID = int64(id)
	}

	if req.PostFormValue("public") != "" {
		public, err := strconv.Atoi(req.PostFormValue("public"))
		if err != nil {
			response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
				Code:    messages.CodeWrongPublic,
				Explain: "invalid public",
			})

			return err
		}

		if public > 0 {
			private = false
		} else if public == 0 {
			private = true
		} else {
			private = true
		}
	} else {
		private = true
	}

	if user.ID == users.PublicUserID {
		private = false
	}

	if fileIDs == nil && text == "" && title == "" {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeWrongFormat,
			Explain: "text or file_id or file or title required",
		})

		return
	}

	id := utils.RandomID()
	name := utils.RandomString(8)

	return h.saveMessage(w, req, int64(id), text, title, fileIDs, parentID, user.ID, private, name)
}

func (h *Handler) saveMessage(w http.ResponseWriter, req *http.Request, id int64, text, title string, fileIDs []int64, parentID int64, userID int64, private bool, name string) error {
	message, err := h.controller.SaveMessage(req.Context(), id, text, title, fileIDs, parentID, userID, private, name)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, server.ErrorCode{
			Code:    messages.CodeSaveFailed,
			Explain: "failed to save message",
		})

		return err
	}

	// TODO: load a user to message by UserID

	return response.WriteOK(w, messages.SendResponse{
		Message: message,
	})
}
