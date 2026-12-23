package http

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/bd878/gallery/server/internal/response"
	server "github.com/bd878/gallery/server/pkg/model"
)

func (h *Handler) UploadFileJsonAPI(w http.ResponseWriter, req *http.Request) (err error) {
	var public int
	values := req.URL.Query()
	if values.Has("public") {
		public, err = strconv.Atoi(values.Get("public"))
		if err != nil {
			response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
				Code:    server.CodeWrongFormat,
				Explain: fmt.Sprintf("wrong \"%s\" query param", "public"),
			})

			return err
		}
	} else {
		public = -1
	}

	return h.uploadFile(w, req, public)
}
