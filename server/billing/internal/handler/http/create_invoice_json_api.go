package http

import (
	"encoding/json"
	"net/http"

	billingmodel "github.com/bd878/gallery/server/billing/pkg/model"
	middleware "github.com/bd878/gallery/server/internal/middleware/http"
	"github.com/bd878/gallery/server/internal/response"
	server "github.com/bd878/gallery/server/pkg/model"
	usersmodel "github.com/bd878/gallery/server/users/pkg/model"
)

func (h *Handler) CreateInvoiceJsonAPI(w http.ResponseWriter, req *http.Request) (err error) {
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

	var request billingmodel.CreateInvoiceRequest
	if err := json.Unmarshal(data, &request); err != nil {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    billingmodel.CodeNoRequest,
			Explain: "failed to parse create request",
		})

		return err
	}

	err = h.controller.CreateInvoice(req.Context(), request.ID, user.ID, request.Total, []byte(request.Metadata), request.Cart)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, server.ErrorCode{
			Code:    server.CodeWrongFormat,
			Explain: "failed to create invoice",
		})

		return err
	}

	return response.WriteOK(w, billingmodel.CreateInvoiceResponse{
		Description: "created",
	})
}
