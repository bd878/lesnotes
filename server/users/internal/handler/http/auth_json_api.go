package http

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/bd878/gallery/server/internal/response"
	server "github.com/bd878/gallery/server/pkg/model"
)

func (h *Handler) AuthJsonAPI(w http.ResponseWriter, req *http.Request) (err error) {
	data, err := io.ReadAll(req.Body)
	defer req.Body.Close()
	if err != nil {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeWrongFormat,
			Explain: "failed to read json body",
		})

		return err
	}

	var request server.ServerRequest
	if err := json.Unmarshal(data, &request); err != nil {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeWrongFormat,
			Explain: "failed to parse json request",
		})

		return err
	}

	if request.Token == "" {
		response.WriteError(w, http.StatusUnauthorized, server.ErrorCode{
			Code:    server.CodeNoToken,
			Explain: "no token",
		})

		return nil
	}

	_, err = h.controller.AuthUser(req.Context(), request.Token)

	return writeAuthResult(w, err)
}
