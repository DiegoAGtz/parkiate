package handler

import (
	"errors"
	"net/http"

	"github.com/diegoagtz/parking/services/payment/application"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type PaymentHandler struct {
	listMethodsUC  *application.ListPaymentMethodsUseCase
	createMethodUC *application.CreatePaymentMethodUseCase
	deleteMethodUC *application.DeletePaymentMethodUseCase
	chargeUC       *application.ChargePaymentUseCase
}

func NewPaymentHandler(
	listMethodsUC *application.ListPaymentMethodsUseCase,
	createMethodUC *application.CreatePaymentMethodUseCase,
	deleteMethodUC *application.DeletePaymentMethodUseCase,
	chargeUC *application.ChargePaymentUseCase,
) *PaymentHandler {
	return &PaymentHandler{
		listMethodsUC:  listMethodsUC,
		createMethodUC: createMethodUC,
		deleteMethodUC: deleteMethodUC,
		chargeUC:       chargeUC,
	}
}

// ListMethods godoc
// @Summary      List saved payment methods
// @Tags         Payments
// @Produce      json
// @Security     BearerAuth
// @Success      200  {array}   handler.PaymentMethodResponse
// @Failure      500  {object}  api.ErrorResponse
// @Router       /payments/methods [get]
func (h *PaymentHandler) ListMethods(c *gin.Context) {
	userID := mustDriverID(c)

	methods, err := h.listMethodsUC.Execute(c.Request.Context(), userID)
	if err != nil {
		_ = c.Error(err)
		c.JSON(http.StatusInternalServerError, errResp("internal_error", "an unexpected error occurred"))
		return
	}

	resp := make([]PaymentMethodResponse, len(methods))
	for i, m := range methods {
		resp[i] = toPaymentMethodResponse(m)
	}
	c.JSON(http.StatusOK, resp)
}

// CreateMethod godoc
// @Summary      Add a payment method
// @Tags         Payments
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body      application.CreatePaymentMethodInput true "Payment method data"
// @Success      201  {object}  handler.PaymentMethodResponse
// @Failure      400  {object}  api.ErrorResponse
// @Failure      500  {object}  api.ErrorResponse
// @Router       /payments/methods [post]
func (h *PaymentHandler) CreateMethod(c *gin.Context) {
	userID := mustDriverID(c)

	var input application.CreatePaymentMethodInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, errResp("invalid_input", err.Error()))
		return
	}

	method, err := h.createMethodUC.Execute(c.Request.Context(), userID, input)
	if err != nil {
		_ = c.Error(err)
		c.JSON(http.StatusInternalServerError, errResp("internal_error", "an unexpected error occurred"))
		return
	}

	c.JSON(http.StatusCreated, toPaymentMethodResponse(method))
}

// DeleteMethod godoc
// @Summary      Remove a payment method
// @Tags         Payments
// @Produce      json
// @Security     BearerAuth
// @Param        id path     string true "Payment method UUID"
// @Success      204  "No Content"
// @Failure      400  {object}  api.ErrorResponse
// @Failure      404  {object}  api.ErrorResponse
// @Failure      409  {object}  api.ErrorResponse
// @Failure      500  {object}  api.ErrorResponse
// @Router       /payments/methods/{id} [delete]
func (h *PaymentHandler) DeleteMethod(c *gin.Context) {
	userID := mustDriverID(c)

	idStr := c.Param("id")
	methodID, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, errResp("invalid_id", "invalid method id"))
		return
	}

	if err := h.deleteMethodUC.Execute(c.Request.Context(), userID, methodID); err != nil {
		switch {
		case errors.Is(err, application.ErrPaymentMethodNotFound):
			c.JSON(http.StatusNotFound, errResp("not_found", "payment method not found"))
		case errors.Is(err, application.ErrCannotDeleteDefaultMethod):
			c.JSON(http.StatusConflict, errResp("conflict", err.Error()))
		default:
			_ = c.Error(err)
			c.JSON(http.StatusInternalServerError, errResp("internal_error", "an unexpected error occurred"))
		}
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

// Charge godoc
// @Summary      Process a payment for a reservation
// @Tags         Payments
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body      application.ChargePaymentInput true "Payment data"
// @Success      201  {object}  handler.PaymentResponse
// @Failure      400  {object}  api.ErrorResponse
// @Failure      403  {object}  api.ErrorResponse
// @Failure      500  {object}  api.ErrorResponse
// @Router       /payments/charge [post]
func (h *PaymentHandler) Charge(c *gin.Context) {
	userID := mustDriverID(c)

	var input application.ChargePaymentInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, errResp("invalid_input", err.Error()))
		return
	}

	payment, err := h.chargeUC.Execute(c.Request.Context(), userID, input)
	if err != nil {
		if errors.Is(err, application.ErrReservationNotOwned) {
			c.JSON(http.StatusForbidden, errResp("forbidden", "reservation does not belong to this driver"))
			return
		}
		_ = c.Error(err)
		c.JSON(http.StatusInternalServerError, errResp("internal_error", "an unexpected error occurred"))
		return
	}

	c.JSON(http.StatusCreated, toPaymentResponse(payment))
}

func mustDriverID(c *gin.Context) uuid.UUID {
	return c.MustGet("driver_id").(uuid.UUID)
}

func errResp(code, message string) gin.H {
	return gin.H{"error": gin.H{"code": code, "message": message}}
}
