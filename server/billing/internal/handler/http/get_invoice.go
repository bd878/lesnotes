package http

import (
	"fmt"
	"net/http"

	billingmodel "github.com/bd878/gallery/server/billing/pkg/model"
	middleware "github.com/bd878/gallery/server/internal/middleware/http"
	"github.com/bd878/gallery/server/internal/response"
	server "github.com/bd878/gallery/server/pkg/model"
	usersmodel "github.com/bd878/gallery/server/users/pkg/model"
)

func (h *Handler) GetInvoice(w http.ResponseWriter, req *http.Request) (err error) {
	var invoiceID string

	user, ok := req.Context().Value(middleware.UserContextKey{}).(*usersmodel.User)
	if !ok {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeNoUser,
			Explain: "user required",
		})

		return
	}

	values := req.URL.Query()

	if values.Has("id") {
		invoiceID = values.Get("id")
		if invoiceID == "" {
			response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
				Code:    server.CodeWrongQuery,
				Explain: fmt.Sprintf("wrong \"%s\" query param", "id"),
			})

			return err
		}
	} else {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeNoID,
			Explain: "no invoice id",
		})

		return err
	}

	invoice, err := h.controller.GetInvoice(req.Context(), invoiceID, user.ID)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, server.ErrorCode{
			Code:    server.CodeWrongFormat,
			Explain: "failed to get invoice",
		})

		return err
	}

	return response.WriteOK(w, billingmodel.GetInvoiceResponse{
		Invoice: invoice,
	})
}
