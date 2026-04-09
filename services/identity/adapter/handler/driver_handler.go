package handler

import (
	"errors"
	"net/http"

	"github.com/diegoagtz/parking/services/identity/application"
	identity_domain "github.com/diegoagtz/parking/services/identity/domain"
	shared_handler "github.com/diegoagtz/parking/shared/handler"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type DriverHandler struct {
	getMeUC         *application.GetMeUseCase
	updateProfileUC *application.UpdateDriverProfileUseCase
	listPlatesUC  *application.ListPlatesUseCase
	createPlateUC *application.CreatePlateUseCase
	deletePlateUC *application.DeletePlateUseCase
}

func NewDriverHandler(
	getMeUC *application.GetMeUseCase,
	updateProfileUC *application.UpdateDriverProfileUseCase,
	listPlatesUC *application.ListPlatesUseCase,
	createPlateUC *application.CreatePlateUseCase,
	deletePlateUC *application.DeletePlateUseCase,
) *DriverHandler {
	return &DriverHandler{
		getMeUC:         getMeUC,
		updateProfileUC: updateProfileUC,
		listPlatesUC:    listPlatesUC,
		createPlateUC:   createPlateUC,
		deletePlateUC:   deletePlateUC,
	}
}

// Me godoc
//
//	@Summary	Get authenticated driver profile
//	@Tags		Drivers
//	@Produce	json
//	@Security	BearerAuth
//	@Success	200	{object}	handler.DriverResponse
//	@Failure	404	{object}	api.ErrorResponse
//	@Failure	500	{object}	api.ErrorResponse
//	@Router		/drivers/me [get]
func (h *DriverHandler) Me(c *gin.Context) {
	userID := shared_handler.MustDriverID(c)

	driver, err := h.getMeUC.Execute(c.Request.Context(), userID)
	if err != nil {
		if errors.Is(err, identity_domain.ErrNotFound) {
			c.JSON(http.StatusNotFound, shared_handler.ErrResp("not_found", "driver profile not found"))
			return
		}
		_ = c.Error(err)
		c.JSON(http.StatusInternalServerError, shared_handler.ErrResp("internal_error", "an unexpected error occurred"))
		return
	}

	c.JSON(http.StatusOK, toDriverResponse(driver))
}

// UpdateProfile godoc
//
//	@Summary	Update driver profile
//	@Tags		Drivers
//	@Accept		json
//	@Produce	json
//	@Security	BearerAuth
//	@Param		body	body		application.UpdateDriverProfileInput	true	"Fields to update"
//	@Success	200		{object}	handler.DriverResponse
//	@Failure	400		{object}	api.ErrorResponse
//	@Failure	500		{object}	api.ErrorResponse
//	@Router		/drivers/me [patch]
func (h *DriverHandler) UpdateProfile(c *gin.Context) {
	userID := shared_handler.MustDriverID(c)

	var input application.UpdateDriverProfileInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, shared_handler.ErrResp("invalid_input", err.Error()))
		return
	}

	driver, err := h.updateProfileUC.Execute(c.Request.Context(), userID, input)
	if err != nil {
		_ = c.Error(err)
		c.JSON(http.StatusInternalServerError, shared_handler.ErrResp("internal_error", "an unexpected error occurred"))
		return
	}

	c.JSON(http.StatusOK, toDriverResponse(driver))
}

// ListPlates godoc
//
//	@Summary	List registered plates
//	@Tags		Drivers
//	@Produce	json
//	@Security	BearerAuth
//	@Success	200	{array}		handler.PlateResponse
//	@Failure	500	{object}	api.ErrorResponse
//	@Router		/drivers/me/plates [get]
func (h *DriverHandler) ListPlates(c *gin.Context) {
	userID := shared_handler.MustDriverID(c)

	plates, err := h.listPlatesUC.Execute(c.Request.Context(), userID)
	if err != nil {
		_ = c.Error(err)
		c.JSON(http.StatusInternalServerError, shared_handler.ErrResp("internal_error", "an unexpected error occurred"))
		return
	}

	resp := make([]PlateResponse, len(plates))
	for i, p := range plates {
		resp[i] = toPlateResponse(p)
	}
	c.JSON(http.StatusOK, resp)
}

// CreatePlate godoc
//
//	@Summary	Register a new plate
//	@Tags		Drivers
//	@Accept		json
//	@Produce	json
//	@Security	BearerAuth
//	@Param		body	body		application.CreatePlateInput	true	"Plate data"
//	@Success	201		{object}	handler.PlateResponse
//	@Failure	400		{object}	api.ErrorResponse
//	@Failure	409		{object}	api.ErrorResponse
//	@Failure	500		{object}	api.ErrorResponse
//	@Router		/drivers/me/plates [post]
func (h *DriverHandler) CreatePlate(c *gin.Context) {
	userID := shared_handler.MustDriverID(c)

	var input application.CreatePlateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, shared_handler.ErrResp("invalid_input", err.Error()))
		return
	}

	plate, err := h.createPlateUC.Execute(c.Request.Context(), userID, input)
	if err != nil {
		if errors.Is(err, application.ErrPlateAlreadyRegistered) {
			c.JSON(http.StatusConflict, shared_handler.ErrResp("plate_taken", err.Error()))
			return
		}
		_ = c.Error(err)
		c.JSON(http.StatusInternalServerError, shared_handler.ErrResp("internal_error", "an unexpected error occurred"))
		return
	}

	c.JSON(http.StatusCreated, toPlateResponse(plate))
}

// DeletePlate godoc
//
//	@Summary	Unregister a plate
//	@Tags		Drivers
//	@Produce	json
//	@Security	BearerAuth
//	@Param		id	path	string	true	"Plate ID"
//	@Success	204		"No Content"
//	@Failure	400		{object}	api.ErrorResponse
//	@Failure	500		{object}	api.ErrorResponse
//	@Router		/drivers/me/plates/{id} [delete]
func (h *DriverHandler) DeletePlate(c *gin.Context) {
	userID := shared_handler.MustDriverID(c)

	plateID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, shared_handler.ErrResp("invalid_input", "invalid plate ID"))
		return
	}

	if err := h.deletePlateUC.Execute(c.Request.Context(), userID, plateID); err != nil {
		_ = c.Error(err)
		c.JSON(http.StatusInternalServerError, shared_handler.ErrResp("internal_error", "an unexpected error occurred"))
		return
	}

	c.JSON(http.StatusNoContent, nil)
}
