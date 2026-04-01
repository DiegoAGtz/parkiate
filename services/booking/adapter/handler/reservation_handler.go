package handler

import (
	"errors"
	"net/http"

	"github.com/diegoagtz/parking/services/booking/application"
	booking_domain "github.com/diegoagtz/parking/services/booking/domain"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ReservationHandler struct {
	createUC       *application.CreateReservationUseCase
	listUC         *application.ListReservationsUseCase
	getConfirmedUC *application.GetConfirmedReservationUseCase
	extendUC       *application.ExtendReservationUseCase
	endUC          *application.EndReservationUseCase
	cancelUC       *application.CancelReservationUseCase
}

func NewReservationHandler(
	createUC *application.CreateReservationUseCase,
	listUC *application.ListReservationsUseCase,
	getConfirmedUC *application.GetConfirmedReservationUseCase,
	extendUC *application.ExtendReservationUseCase,
	endUC *application.EndReservationUseCase,
	cancelUC *application.CancelReservationUseCase,
) *ReservationHandler {
	return &ReservationHandler{
		createUC:       createUC,
		listUC:         listUC,
		getConfirmedUC: getConfirmedUC,
		extendUC:       extendUC,
		endUC:          endUC,
		cancelUC:       cancelUC,
	}
}

// Create godoc
// @Summary      Create a reservation
// @Tags         Reservations
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body      application.CreateReservationInput true "Reservation data"
// @Success      201  {object}  handler.ReservationResponse
// @Failure      400  {object}  api.ErrorResponse
// @Failure      500  {object}  api.ErrorResponse
// @Router       /reservations [post]
func (h *ReservationHandler) Create(c *gin.Context) {
	userID := mustDriverID(c)

	var input application.CreateReservationInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, errResp("invalid_input", err.Error()))
		return
	}

	input.DriverID = userID

	res, err := h.createUC.Execute(c.Request.Context(), input)
	if err != nil {
		switch {
		case errors.Is(err, application.ErrSpotNotAvailable), errors.Is(err, application.ErrInvalidDates):
			c.JSON(http.StatusBadRequest, errResp("bad_request", err.Error()))
		default:
			_ = c.Error(err)
			c.JSON(http.StatusInternalServerError, errResp("internal_error", "an unexpected error occurred"))
		}
		return
	}

	c.JSON(http.StatusCreated, toReservationResponse(res))
}

// List godoc
// @Summary      List driver's reservations
// @Tags         Reservations
// @Produce      json
// @Security     BearerAuth
// @Param        status query    string false "Filter by status (pending, confirmed, completed, cancelled)"
// @Success      200  {array}   handler.ReservationResponse
// @Failure      500  {object}  api.ErrorResponse
// @Router       /reservations [get]
func (h *ReservationHandler) List(c *gin.Context) {
	userID := mustDriverID(c)
	status := c.Query("status")

	reservations, err := h.listUC.Execute(c.Request.Context(), userID, status)
	if err != nil {
		_ = c.Error(err)
		c.JSON(http.StatusInternalServerError, errResp("internal_error", "an unexpected error occurred"))
		return
	}

	resp := make([]ReservationResponse, len(reservations))
	for i, r := range reservations {
		resp[i] = toReservationResponse(r)
	}
	c.JSON(http.StatusOK, resp)
}

// GetConfirmed godoc
// @Summary      Get active confirmed reservation
// @Tags         Reservations
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  handler.ReservationResponse
// @Failure      404  {object}  api.ErrorResponse
// @Failure      500  {object}  api.ErrorResponse
// @Router       /reservations/confirmed [get]
func (h *ReservationHandler) GetConfirmed(c *gin.Context) {
	userID := mustDriverID(c)

	reservation, err := h.getConfirmedUC.Execute(c.Request.Context(), userID)
	if err != nil {
		if errors.Is(err, booking_domain.ErrNotFound) {
			c.JSON(http.StatusNotFound, errResp("not_found", "no confirmed reservation found"))
			return
		}
		_ = c.Error(err)
		c.JSON(http.StatusInternalServerError, errResp("internal_error", "an unexpected error occurred"))
		return
	}

	c.JSON(http.StatusOK, toReservationResponse(reservation))
}

// Extend godoc
// @Summary      Extend a reservation's checkout time
// @Tags         Reservations
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id   path     string                          true "Reservation UUID"
// @Param        body body     application.ExtendReservationInput true "New checkout time"
// @Success      200  {object}  handler.ReservationResponse
// @Failure      400  {object}  api.ErrorResponse
// @Failure      404  {object}  api.ErrorResponse
// @Failure      500  {object}  api.ErrorResponse
// @Router       /reservations/{id}/extend [patch]
func (h *ReservationHandler) Extend(c *gin.Context) {
	userID := mustDriverID(c)

	idStr := c.Param("id")
	reservationID, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, errResp("invalid_id", "invalid reservation id"))
		return
	}

	var input application.ExtendReservationInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, errResp("invalid_input", err.Error()))
		return
	}

	reservation, err := h.extendUC.Execute(c.Request.Context(), reservationID, userID, input)
	if err != nil {
		switch {
		case errors.Is(err, booking_domain.ErrNotFound):
			c.JSON(http.StatusNotFound, errResp("not_found", "reservation not found"))
		case errors.Is(err, application.ErrReservationNotExtendable), errors.Is(err, application.ErrInvalidExtendDate):
			c.JSON(http.StatusBadRequest, errResp("bad_request", err.Error()))
		default:
			_ = c.Error(err)
			c.JSON(http.StatusInternalServerError, errResp("internal_error", "an unexpected error occurred"))
		}
		return
	}

	c.JSON(http.StatusOK, toReservationResponse(reservation))
}

// End godoc
// @Summary      End a reservation early
// @Tags         Reservations
// @Produce      json
// @Security     BearerAuth
// @Param        id path     string true "Reservation UUID"
// @Success      200  {object}  handler.EndReservationResponse
// @Failure      400  {object}  api.ErrorResponse
// @Failure      404  {object}  api.ErrorResponse
// @Failure      500  {object}  api.ErrorResponse
// @Router       /reservations/{id}/end [patch]
func (h *ReservationHandler) End(c *gin.Context) {
	userID := mustDriverID(c)

	idStr := c.Param("id")
	reservationID, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, errResp("invalid_id", "invalid reservation id"))
		return
	}

	output, err := h.endUC.Execute(c.Request.Context(), reservationID, userID)
	if err != nil {
		switch {
		case errors.Is(err, booking_domain.ErrNotFound):
			c.JSON(http.StatusNotFound, errResp("not_found", "reservation not found"))
		case errors.Is(err, application.ErrReservationNotConfirmed):
			c.JSON(http.StatusBadRequest, errResp("bad_request", err.Error()))
		default:
			_ = c.Error(err)
			c.JSON(http.StatusInternalServerError, errResp("internal_error", "an unexpected error occurred"))
		}
		return
	}

	c.JSON(http.StatusOK, toEndReservationResponse(output))
}

// Cancel godoc
// @Summary      Cancel a reservation
// @Tags         Reservations
// @Produce      json
// @Security     BearerAuth
// @Param        id path     string true "Reservation UUID"
// @Success      204  "No Content"
// @Failure      400  {object}  api.ErrorResponse
// @Failure      404  {object}  api.ErrorResponse
// @Failure      500  {object}  api.ErrorResponse
// @Router       /reservations/{id} [delete]
func (h *ReservationHandler) Cancel(c *gin.Context) {
	userID := mustDriverID(c)

	idStr := c.Param("id")
	reservationID, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, errResp("invalid_id", "invalid reservation id"))
		return
	}

	if err := h.cancelUC.Execute(c.Request.Context(), reservationID, userID); err != nil {
		switch {
		case errors.Is(err, booking_domain.ErrNotFound):
			c.JSON(http.StatusNotFound, errResp("not_found", "reservation not found"))
		case errors.Is(err, application.ErrReservationNotCancellable):
			c.JSON(http.StatusBadRequest, errResp("bad_request", err.Error()))
		default:
			_ = c.Error(err)
			c.JSON(http.StatusInternalServerError, errResp("internal_error", "an unexpected error occurred"))
		}
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

func mustDriverID(c *gin.Context) uuid.UUID {
	return c.MustGet("driver_id").(uuid.UUID)
}

func errResp(code, message string) gin.H {
	return gin.H{"error": gin.H{"code": code, "message": message}}
}
