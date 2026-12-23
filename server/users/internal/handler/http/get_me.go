package http

import (
	"net/http"

	middleware "github.com/bd878/gallery/server/internal/middleware/http"
	"github.com/bd878/gallery/server/internal/response"
	server "github.com/bd878/gallery/server/pkg/model"
	users "github.com/bd878/gallery/server/users/pkg/model"
)

func (h *Handler) GetMe(w http.ResponseWriter, req *http.Request) (err error) {
	user, ok := req.Context().Value(middleware.UserContextKey{}).(*users.User)
	if !ok || user == nil {
		response.WriteError(w, http.StatusInternalServerError, server.ErrorCode{
			Code:    server.CodeNoUser,
			Explain: "cannot find user",
		})

		return
	}

	if user.ID == users.PublicUserID {
		response.WriteError(w, http.StatusUnauthorized, server.ErrorCode{
			Code:    server.CodeNoUser,
			Explain: "not authorized",
		})

		return
	}

	return response.WriteOK(w, users.GetMeResponse{
		ID:        user.ID,
		Login:     user.Login,
		IsPremium: user.IsPremium,
		Metadata:  user.Metadata,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	})
}
