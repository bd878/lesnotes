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

func (h *Handler) ListTranslationsJsonAPI(w http.ResponseWriter, req *http.Request) (err error) {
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

	var request model.ListTranslationsRequest
	if err = json.Unmarshal(data, &request); err != nil {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeWrongFormat,
			Explain: "failed to parse request",
		})

		return
	}

	if request.MessageID == 0 {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    model.CodeNoMessageID,
			Explain: "message field is empty",
		})

		return
	}

	if request.MessageID != 0 && request.Name != "" {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeWrongQuery,
			Explain: "both message and name params are given",
		})

		return
	}

	translations, err := h.translationsController.ListTranslations(req.Context(), user.ID, request.MessageID, request.Name)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, server.ErrorCode{
			Code:    model.CodeReadFailed,
			Explain: "failed to list translations",
		})

		return
	}

	return response.WriteOK(w, model.ListTranslationsResponse{
		Translations: translations,
	})
}
