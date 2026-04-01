package handler

import (
	"errors"
	"net/http"

	"github.com/diegoagtz/parking/services/identity/application"
	identity_domain "github.com/diegoagtz/parking/services/identity/domain"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type DriverHandler struct {
	getMeUC         *application.GetMeUseCase
	updateProfileUC *application.UpdateDriverProfileUseCase
	listVehiclesUC  *application.ListVehiclesUseCase
	createVehicleUC *application.CreateVehicleUseCase
	deleteVehicleUC *application.DeleteVehicleUseCase
}

func NewDriverHandler(
	getMeUC *application.GetMeUseCase,
	updateProfileUC *application.UpdateDriverProfileUseCase,
	listVehiclesUC *application.ListVehiclesUseCase,
	createVehicleUC *application.CreateVehicleUseCase,
	deleteVehicleUC *application.DeleteVehicleUseCase,
) *DriverHandler {
	return &DriverHandler{
		getMeUC:         getMeUC,
		updateProfileUC: updateProfileUC,
		listVehiclesUC:  listVehiclesUC,
		createVehicleUC: createVehicleUC,
		deleteVehicleUC: deleteVehicleUC,
	}
}

// Me godoc
// @Summary      Get authenticated driver profile
// @Tags         Drivers
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  handler.DriverResponse
// @Failure      404  {object}  api.ErrorResponse
// @Failure      500  {object}  api.ErrorResponse
// @Router       /drivers/me [get]
func (h *DriverHandler) Me(c *gin.Context) {
	userID := mustDriverID(c)

	driver, err := h.getMeUC.Execute(c.Request.Context(), userID)
	if err != nil {
		if errors.Is(err, identity_domain.ErrNotFound) {
			c.JSON(http.StatusNotFound, errorResponse("not_found", "driver profile not found"))
			return
		}
		_ = c.Error(err)
		c.JSON(http.StatusInternalServerError, errorResponse("internal_error", "an unexpected error occurred"))
		return
	}

	c.JSON(http.StatusOK, toDriverResponse(driver))
}

// UpdateProfile godoc
// @Summary      Update driver profile
// @Tags         Drivers
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body      application.UpdateDriverProfileInput true "Fields to update"
// @Success      200  {object}  handler.DriverResponse
// @Failure      400  {object}  api.ErrorResponse
// @Failure      500  {object}  api.ErrorResponse
// @Router       /drivers/me [patch]
func (h *DriverHandler) UpdateProfile(c *gin.Context) {
	userID := mustDriverID(c)

	var input application.UpdateDriverProfileInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse("invalid_input", err.Error()))
		return
	}

	driver, err := h.updateProfileUC.Execute(c.Request.Context(), userID, input)
	if err != nil {
		_ = c.Error(err)
		c.JSON(http.StatusInternalServerError, errorResponse("internal_error", "an unexpected error occurred"))
		return
	}

	c.JSON(http.StatusOK, toDriverResponse(driver))
}

// ListVehicles godoc
// @Summary      List registered vehicles
// @Tags         Drivers
// @Produce      json
// @Security     BearerAuth
// @Success      200  {array}   handler.PlateResponse
// @Failure      500  {object}  api.ErrorResponse
// @Router       /drivers/me/vehicles [get]
func (h *DriverHandler) ListVehicles(c *gin.Context) {
	userID := mustDriverID(c)

	plates, err := h.listVehiclesUC.Execute(c.Request.Context(), userID)
	if err != nil {
		_ = c.Error(err)
		c.JSON(http.StatusInternalServerError, errorResponse("internal_error", "an unexpected error occurred"))
		return
	}

	resp := make([]PlateResponse, len(plates))
	for i, p := range plates {
		resp[i] = toPlateResponse(p)
	}
	c.JSON(http.StatusOK, resp)
}

// CreateVehicle godoc
// @Summary      Register a new vehicle
// @Tags         Drivers
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body      application.CreateVehicleInput true "Vehicle data"
// @Success      201  {object}  handler.PlateResponse
// @Failure      400  {object}  api.ErrorResponse
// @Failure      409  {object}  api.ErrorResponse
// @Failure      500  {object}  api.ErrorResponse
// @Router       /drivers/me/vehicles [post]
func (h *DriverHandler) CreateVehicle(c *gin.Context) {
	userID := mustDriverID(c)

	var input application.CreateVehicleInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, errorResponse("invalid_input", err.Error()))
		return
	}

	plate, err := h.createVehicleUC.Execute(c.Request.Context(), userID, input)
	if err != nil {
		if errors.Is(err, application.ErrPlateAlreadyRegistered) {
			c.JSON(http.StatusConflict, errorResponse("plate_taken", err.Error()))
			return
		}
		_ = c.Error(err)
		c.JSON(http.StatusInternalServerError, errorResponse("internal_error", "an unexpected error occurred"))
		return
	}

	c.JSON(http.StatusCreated, toPlateResponse(plate))
}

// DeleteVehicle godoc
// @Summary      Unregister a vehicle
// @Tags         Drivers
// @Produce      json
// @Security     BearerAuth
// @Param        plate path     string true "Plate number"
// @Success      204   "No Content"
// @Failure      500   {object} api.ErrorResponse
// @Router       /drivers/me/vehicles/{plate} [delete]
func (h *DriverHandler) DeleteVehicle(c *gin.Context) {
	userID := mustDriverID(c)
	plateNumber := c.Param("plate")

	if err := h.deleteVehicleUC.Execute(c.Request.Context(), userID, plateNumber); err != nil {
		_ = c.Error(err)
		c.JSON(http.StatusInternalServerError, errorResponse("internal_error", "an unexpected error occurred"))
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

// mustDriverID extracts the authenticated driver UUID from Gin context.
// Panics only if the auth middleware is missing (programming error).
func mustDriverID(c *gin.Context) uuid.UUID {
	return c.MustGet("driver_id").(uuid.UUID)
}

func errorResponse(code, message string) gin.H {
	return gin.H{"error": gin.H{"code": code, "message": message}}
}
