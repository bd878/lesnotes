package response

import (
	"encoding/json"
	"log/slog"
	"net/http"

	server "github.com/bd878/gallery/server/pkg/model"
)

func WriteError(w http.ResponseWriter, status int, detail server.ErrorCode) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	err := json.NewEncoder(w).Encode(server.ServerResponse{
		Status: "error",
		Error:  &detail,
	})
	if err != nil {
		slog.Error("failed to write error response", "error", err)
	}
}

func WriteOK(w http.ResponseWriter, value any) error {
	response, err := json.Marshal(value)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, server.ErrorCode{
			Code:    server.CodeEncodeFailed,
			Explain: "failed to encode response",
		})

		return err
	}

	w.Header().Set("Content-Type", "application/json")
	return json.NewEncoder(w).Encode(server.ServerResponse{
		Status:   "ok",
		Response: response,
	})
}
