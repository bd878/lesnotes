package http

import (
	"fmt"
	"net/http"
	"strconv"

	billingmodel "github.com/bd878/gallery/server/billing/pkg/model"
	middleware "github.com/bd878/gallery/server/internal/middleware/http"
	"github.com/bd878/gallery/server/internal/response"
	server "github.com/bd878/gallery/server/pkg/model"
	usersmodel "github.com/bd878/gallery/server/users/pkg/model"
)

func (h *Handler) GetPayment(w http.ResponseWriter, req *http.Request) (err error) {
	var paymentID int64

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
		id, err := strconv.Atoi(values.Get("id"))
		if err != nil {
			response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
				Code:    server.CodeWrongQuery,
				Explain: fmt.Sprintf("wrong \"%s\" query param", "id"),
			})

			return err
		}

		paymentID = int64(id)
	} else {
		response.WriteError(w, http.StatusBadRequest, server.ErrorCode{
			Code:    server.CodeNoID,
			Explain: "no payment id",
		})

		return err
	}

	payment, err := h.controller.GetPayment(req.Context(), paymentID, user.ID)
	if err != nil {
		response.WriteError(w, http.StatusInternalServerError, server.ErrorCode{
			Code:    server.CodeWrongFormat,
			Explain: "failed to get payment",
		})

		return err
	}

	return response.WriteOK(w, billingmodel.GetPaymentResponse{
		Payment: payment,
	})
}
