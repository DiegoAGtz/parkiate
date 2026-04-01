package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/diegoagtz/parking/services/parking/application"
	"github.com/diegoagtz/parking/services/parking/domain"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ParkingHandler struct {
	discoveryUC    *application.DiscoveryUseCase
	detailsUC      *application.DetailsUseCase
	timetableUC    *application.GetTimetableUseCase
	listRatingsUC  *application.ListRatingsUseCase
	getRatingUC    *application.GetRatingUseCase
	createRatingUC *application.CreateRatingUseCase
}

func NewParkingHandler(
	discoveryUC *application.DiscoveryUseCase,
	detailsUC *application.DetailsUseCase,
	timetableUC *application.GetTimetableUseCase,
	listRatingsUC *application.ListRatingsUseCase,
	getRatingUC *application.GetRatingUseCase,
	createRatingUC *application.CreateRatingUseCase,
) *ParkingHandler {
	return &ParkingHandler{
		discoveryUC:    discoveryUC,
		detailsUC:      detailsUC,
		timetableUC:    timetableUC,
		listRatingsUC:  listRatingsUC,
		getRatingUC:    getRatingUC,
		createRatingUC: createRatingUC,
	}
}

const maxListLimit = 100
const maxPinsLimit = 500

// List godoc
// @Summary      Discover parkings
// @Description  List parkings with optional text search and geo-filtering. When lat/lng are provided, results are sorted by distance.
// @Tags         Parkings
// @Produce      json
// @Param        query     query    string  false "Text search"
// @Param        lat       query    number  false "Latitude for nearby search"
// @Param        lng       query    number  false "Longitude for nearby search"
// @Param        radius_km query    number  false "Search radius in km (default 5)"
// @Param        page      query    int     false "Page number (default 1)"
// @Param        limit     query    int     false "Results per page (default 20, max 100)"
// @Success      200  {object}  handler.PagedResponse[handler.ParkingResponse]
// @Failure      400  {object}  api.ErrorResponse
// @Failure      500  {object}  api.ErrorResponse
// @Router       /parkings [get]
func (h *ParkingHandler) List(c *gin.Context) {
	params := domain.ListParams{
		Query: c.Query("query"),
		Page:  1,
		Limit: 20,
	}

	if pageStr := c.Query("page"); pageStr != "" {
		if v, err := strconv.Atoi(pageStr); err == nil && v > 0 {
			params.Page = v
		}
	}
	if limitStr := c.Query("limit"); limitStr != "" {
		if v, err := strconv.Atoi(limitStr); err == nil && v > 0 && v <= maxListLimit {
			params.Limit = v
		}
	}

	latStr := c.Query("lat")
	lngStr := c.Query("lng")
	if latStr != "" && lngStr != "" {
		lat, latErr := strconv.ParseFloat(latStr, 64)
		lng, lngErr := strconv.ParseFloat(lngStr, 64)
		if latErr != nil || lngErr != nil {
			c.JSON(http.StatusBadRequest, errResp("invalid_params", "lat and lng must be valid numbers"))
			return
		}
		params.Lat = &lat
		params.Lng = &lng

		if radiusStr := c.Query("radius_km"); radiusStr != "" {
			if v, err := strconv.ParseFloat(radiusStr, 64); err == nil && v > 0 {
				params.RadiusKm = v
			}
		}
		if params.RadiusKm <= 0 {
			params.RadiusKm = 5.0
		}
	}

	result, err := h.discoveryUC.List(c.Request.Context(), params)
	if err != nil {
		_ = c.Error(err)
		c.JSON(http.StatusInternalServerError, errResp("internal_error", "an unexpected error occurred"))
		return
	}

	c.JSON(http.StatusOK, toPagedParkingResponse(result))
}

// Pins godoc
// @Summary      Get parking map pins
// @Description  Lightweight endpoint returning only coordinates and names for map rendering.
// @Tags         Parkings
// @Produce      json
// @Param        query     query    string  false "Text search"
// @Param        lat       query    number  false "Latitude for nearby search"
// @Param        lng       query    number  false "Longitude for nearby search"
// @Param        radius_km query    number  false "Search radius in km (default 5)"
// @Param        page      query    int     false "Page number (default 1)"
// @Param        limit     query    int     false "Results per page (default 200, max 500)"
// @Success      200  {object}  handler.PagedResponse[handler.ParkingPinResponse]
// @Failure      400  {object}  api.ErrorResponse
// @Failure      500  {object}  api.ErrorResponse
// @Router       /parkings/pins [get]
func (h *ParkingHandler) Pins(c *gin.Context) {
	params := domain.ListParams{
		Query: c.Query("query"),
		Page:  1,
		Limit: 200,
	}

	if pageStr := c.Query("page"); pageStr != "" {
		if v, err := strconv.Atoi(pageStr); err == nil && v > 0 {
			params.Page = v
		}
	}
	if limitStr := c.Query("limit"); limitStr != "" {
		if v, err := strconv.Atoi(limitStr); err == nil && v > 0 && v <= maxPinsLimit {
			params.Limit = v
		}
	}

	latStr := c.Query("lat")
	lngStr := c.Query("lng")
	if latStr != "" && lngStr != "" {
		lat, latErr := strconv.ParseFloat(latStr, 64)
		lng, lngErr := strconv.ParseFloat(lngStr, 64)
		if latErr != nil || lngErr != nil {
			c.JSON(http.StatusBadRequest, errResp("invalid_params", "lat and lng must be valid numbers"))
			return
		}
		params.Lat = &lat
		params.Lng = &lng

		if radiusStr := c.Query("radius_km"); radiusStr != "" {
			if v, err := strconv.ParseFloat(radiusStr, 64); err == nil && v > 0 {
				params.RadiusKm = v
			}
		}
		if params.RadiusKm <= 0 {
			params.RadiusKm = 5.0
		}
	}

	result, err := h.discoveryUC.ListPins(c.Request.Context(), params)
	if err != nil {
		_ = c.Error(err)
		c.JSON(http.StatusInternalServerError, errResp("internal_error", "an unexpected error occurred"))
		return
	}

	c.JSON(http.StatusOK, toPagedPinResponse(result))
}

// GetByID godoc
// @Summary      Get parking details
// @Tags         Parkings
// @Produce      json
// @Param        parkingId path     string true "Parking UUID"
// @Success      200  {object}  handler.ParkingResponse
// @Failure      400  {object}  api.ErrorResponse
// @Failure      404  {object}  api.ErrorResponse
// @Failure      500  {object}  api.ErrorResponse
// @Router       /parkings/{parkingId} [get]
func (h *ParkingHandler) GetByID(c *gin.Context) {
	id, err := parseParkingID(c)
	if err != nil {
		return
	}

	parking, err := h.detailsUC.GetParkingDetails(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			c.JSON(http.StatusNotFound, errResp("not_found", "parking not found"))
			return
		}
		_ = c.Error(err)
		c.JSON(http.StatusInternalServerError, errResp("internal_error", "an unexpected error occurred"))
		return
	}

	c.JSON(http.StatusOK, toParkingResponse(parking))
}

// GetSpots godoc
// @Summary      List parking spots
// @Tags         Parkings
// @Produce      json
// @Param        parkingId    path     string  true  "Parking UUID"
// @Param        is_available query    bool    false "Filter by availability (default true)"
// @Param        size         query    string  false "Filter by size (compact, standard, oversized)"
// @Success      200  {array}   handler.ParkingSpotResponse
// @Failure      400  {object}  api.ErrorResponse
// @Failure      500  {object}  api.ErrorResponse
// @Router       /parkings/{parkingId}/spots [get]
func (h *ParkingHandler) GetSpots(c *gin.Context) {
	id, err := parseParkingID(c)
	if err != nil {
		return
	}

	isAvailableStr := c.DefaultQuery("is_available", "true")
	isAvailable, _ := strconv.ParseBool(isAvailableStr)
	size := c.Query("size")

	spots, err := h.detailsUC.GetParkingSpots(c.Request.Context(), id, isAvailable, size)
	if err != nil {
		_ = c.Error(err)
		c.JSON(http.StatusInternalServerError, errResp("internal_error", "an unexpected error occurred"))
		return
	}

	resp := make([]ParkingSpotResponse, len(spots))
	for i, s := range spots {
		resp[i] = toSpotResponse(s)
	}
	c.JSON(http.StatusOK, resp)
}

// GetAmenities godoc
// @Summary      List parking amenities
// @Tags         Parkings
// @Produce      json
// @Param        parkingId path     string true "Parking UUID"
// @Success      200  {array}   handler.AmenityResponse
// @Failure      400  {object}  api.ErrorResponse
// @Failure      500  {object}  api.ErrorResponse
// @Router       /parkings/{parkingId}/amenities [get]
func (h *ParkingHandler) GetAmenities(c *gin.Context) {
	id, err := parseParkingID(c)
	if err != nil {
		return
	}

	amenities, err := h.detailsUC.GetParkingAmenities(c.Request.Context(), id)
	if err != nil {
		_ = c.Error(err)
		c.JSON(http.StatusInternalServerError, errResp("internal_error", "an unexpected error occurred"))
		return
	}

	resp := make([]AmenityResponse, len(amenities))
	for i, a := range amenities {
		resp[i] = toAmenityResponse(a)
	}
	c.JSON(http.StatusOK, resp)
}

// GetTimetable godoc
// @Summary      Get parking operating hours
// @Tags         Parkings
// @Produce      json
// @Param        parkingId path     string true "Parking UUID"
// @Success      200  {array}   handler.TimetableEntryResponse
// @Failure      400  {object}  api.ErrorResponse
// @Failure      500  {object}  api.ErrorResponse
// @Router       /parkings/{parkingId}/timetable [get]
func (h *ParkingHandler) GetTimetable(c *gin.Context) {
	id, err := parseParkingID(c)
	if err != nil {
		return
	}

	entries, err := h.timetableUC.Execute(c.Request.Context(), id)
	if err != nil {
		_ = c.Error(err)
		c.JSON(http.StatusInternalServerError, errResp("internal_error", "an unexpected error occurred"))
		return
	}

	resp := make([]TimetableEntryResponse, len(entries))
	for i, e := range entries {
		resp[i] = toTimetableEntryResponse(e)
	}
	c.JSON(http.StatusOK, resp)
}

// ListRatings godoc
// @Summary      List parking ratings
// @Tags         Parkings
// @Produce      json
// @Param        parkingId path     string true "Parking UUID"
// @Success      200  {array}   handler.RatingResponse
// @Failure      400  {object}  api.ErrorResponse
// @Failure      500  {object}  api.ErrorResponse
// @Router       /parkings/{parkingId}/ratings [get]
func (h *ParkingHandler) ListRatings(c *gin.Context) {
	id, err := parseParkingID(c)
	if err != nil {
		return
	}

	ratings, err := h.listRatingsUC.Execute(c.Request.Context(), id)
	if err != nil {
		_ = c.Error(err)
		c.JSON(http.StatusInternalServerError, errResp("internal_error", "an unexpected error occurred"))
		return
	}

	resp := make([]RatingResponse, len(ratings))
	for i, r := range ratings {
		resp[i] = toRatingResponse(r)
	}
	c.JSON(http.StatusOK, resp)
}

// GetRating godoc
// @Summary      Get driver's rating for a reservation
// @Tags         Reservations
// @Produce      json
// @Security     BearerAuth
// @Param        reservationId path     string true "Reservation UUID"
// @Success      200  {object}  handler.RatingResponse
// @Failure      400  {object}  api.ErrorResponse
// @Failure      404  {object}  api.ErrorResponse
// @Failure      500  {object}  api.ErrorResponse
// @Router       /reservations/{reservationId}/rating [get]
func (h *ParkingHandler) GetRating(c *gin.Context) {
	driverID := mustDriverID(c)

	idStr := c.Param("reservationId")
	reservationID, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, errResp("invalid_id", "invalid reservation id"))
		return
	}

	rating, err := h.getRatingUC.Execute(c.Request.Context(), reservationID, driverID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			c.JSON(http.StatusNotFound, errResp("not_found", "rating not found"))
			return
		}
		_ = c.Error(err)
		c.JSON(http.StatusInternalServerError, errResp("internal_error", "an unexpected error occurred"))
		return
	}

	c.JSON(http.StatusOK, toRatingResponse(rating))
}

// CreateRating godoc
// @Summary      Submit a rating for a reservation
// @Tags         Reservations
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        reservationId path     string                      true "Reservation UUID"
// @Param        body          body     application.CreateRatingInput true "Rating data"
// @Success      201  {object}  handler.RatingResponse
// @Failure      400  {object}  api.ErrorResponse
// @Failure      403  {object}  api.ErrorResponse
// @Failure      409  {object}  api.ErrorResponse
// @Failure      500  {object}  api.ErrorResponse
// @Router       /reservations/{reservationId}/rating [post]
func (h *ParkingHandler) CreateRating(c *gin.Context) {
	driverID := mustDriverID(c)

	idStr := c.Param("reservationId")
	reservationID, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, errResp("invalid_id", "invalid reservation id"))
		return
	}

	var input application.CreateRatingInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, errResp("invalid_input", err.Error()))
		return
	}

	rating, err := h.createRatingUC.Execute(c.Request.Context(), reservationID, driverID, input)
	if err != nil {
		switch {
		case errors.Is(err, application.ErrReservationNotOwned):
			c.JSON(http.StatusForbidden, errResp("forbidden", "reservation does not belong to this driver"))
		case errors.Is(err, application.ErrRatingAlreadySubmitted):
			c.JSON(http.StatusConflict, errResp("already_submitted", err.Error()))
		case errors.Is(err, application.ErrRatingInvalidRange):
			c.JSON(http.StatusBadRequest, errResp("invalid_rating", err.Error()))
		default:
			_ = c.Error(err)
			c.JSON(http.StatusInternalServerError, errResp("internal_error", "an unexpected error occurred"))
		}
		return
	}

	c.JSON(http.StatusCreated, toRatingResponse(rating))
}

func parseParkingID(c *gin.Context) (uuid.UUID, error) {
	idStr := c.Param("parkingId")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, errResp("invalid_id", "invalid parking id"))
		return uuid.Nil, err
	}
	return id, nil
}

func mustDriverID(c *gin.Context) uuid.UUID {
	return c.MustGet("driver_id").(uuid.UUID)
}

func errResp(code, message string) gin.H {
	return gin.H{"error": gin.H{"code": code, "message": message}}
}
