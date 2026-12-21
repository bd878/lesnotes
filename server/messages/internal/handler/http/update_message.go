package http

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	middleware "github.com/bd878/gallery/server/internal/middleware/http"
	messages "github.com/bd878/gallery/server/messages/pkg/model"
	server "github.com/bd878/gallery/server/pkg/model"
	users "github.com/bd878/gallery/server/users/pkg/model"
)

func (h *Handler) UpdateMessage(w http.ResponseWriter, req *http.Request) (err error) {
	var (
		id      int64
		fileIDs []int64
	)

	user, ok := req.Context().Value(middleware.UserContextKey{}).(*users.User)
	if !ok {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(server.ServerResponse{
			Status: "error",
			Error: &server.ErrorCode{
				Code:    server.CodeNoUser,
				Explain: "user required",
			},
		})

		return
	}

	if req.PostFormValue("id") != "" {
		messageID, err := strconv.Atoi(req.PostFormValue("id"))
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(server.ServerResponse{
				Status: "error",
				Error: &server.ErrorCode{
					Code:    server.CodeNoID,
					Explain: "invalid id",
				},
			})

			return err
		}

		id = int64(messageID)
	} else {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(server.ServerResponse{
			Status: "error",
			Error: &server.ErrorCode{
				Code:    server.CodeNoID,
				Explain: "empty message id",
			},
		})

		return
	}

	text := req.PostFormValue("text")
	title := req.PostFormValue("title")
	name := req.PostFormValue("name")

	if req.PostFormValue("file_ids") != "" {
		if err = json.Unmarshal([]byte(req.PostFormValue("file_ids")), &fileIDs); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(server.ServerResponse{
				Status: "error",
				Error: &server.ErrorCode{
					Code:    server.CodeWrongFormat,
					Explain: "cannot parse file_ids",
				},
			})

			return
		}
	}

	return h.updateMessage(req.Context(), w, id, user, &text, &title, &name, fileIDs)
}

func (h *Handler) updateMessage(ctx context.Context, w http.ResponseWriter, messageID int64, user *users.User, text, title, name *string, fileIDs []int64) (err error) {
	if user.ID == users.PublicUserID {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(server.ServerResponse{
			Status: "error",
			Error: &server.ErrorCode{
				Code:    messages.CodeMessagePublic,
				Explain: "cannot move public message",
			},
		})

		return
	}

	if text == nil && title == nil && len(fileIDs) == 0 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(server.ServerResponse{
			Status: "error",
			Error: &server.ErrorCode{
				Code:    server.CodeWrongFormat,
				Explain: "either text or title or file_ids must be provided",
			},
		})

		return nil
	}

	err = h.controller.UpdateMessage(ctx, messageID, text, title, name, fileIDs, user.ID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(server.ServerResponse{
			Status: "error",
			Error: &server.ErrorCode{
				Code:    messages.CodeUpdateFailed,
				Explain: "failed to update message",
			},
		})

		return err
	}

	response, err := json.Marshal(messages.UpdateResponse{
		ID: messageID,
		Description: "updated",
	})
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return err
	}

	json.NewEncoder(w).Encode(server.ServerResponse{
		Status:   "ok",
		Response: json.RawMessage(response),
	})

	return nil
}
