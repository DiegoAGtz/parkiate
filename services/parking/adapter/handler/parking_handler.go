package handler

import (
	"net/http"
	"strconv"

	"github.com/diegoagtz/parking/services/parking/application"
	"github.com/diegoagtz/parking/services/parking/domain"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ParkingHandler struct {
	discoveryUC *application.DiscoveryUseCase
	detailsUC   *application.DetailsUseCase
}

func NewParkingHandler(discoveryUC *application.DiscoveryUseCase, detailsUC *application.DetailsUseCase) *ParkingHandler {
	return &ParkingHandler{
		discoveryUC: discoveryUC,
		detailsUC:   detailsUC,
	}
}

func (h *ParkingHandler) Nearby(c *gin.Context) {
	latStr := c.Query("lat")
	lngStr := c.Query("lng")
	radiusStr := c.DefaultQuery("radius_km", "5.0")
	limitStr := c.DefaultQuery("limit", "20")

	lat, _ := strconv.ParseFloat(latStr, 64)
	lng, _ := strconv.ParseFloat(lngStr, 64)
	radius, _ := strconv.ParseFloat(radiusStr, 64)
	limit, _ := strconv.Atoi(limitStr)

	if lat == 0 || lng == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "lat and lng are required"})
		return
	}

	parkings, err := h.discoveryUC.FindNearby(c.Request.Context(), domain.FindNearbyParams{
		Lat:      lat,
		Lng:      lng,
		RadiusKm: radius,
		Limit:    limit,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, parkings)
}

func (h *ParkingHandler) Search(c *gin.Context) {
	query := c.Query("query")
	pageStr := c.DefaultQuery("page", "1")
	limitStr := c.DefaultQuery("limit", "20")

	page, _ := strconv.Atoi(pageStr)
	limit, _ := strconv.Atoi(limitStr)

	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "query is required"})
		return
	}

	parkings, err := h.discoveryUC.Search(c.Request.Context(), domain.SearchParams{
		Query: query,
		Page:  page,
		Limit: limit,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, parkings)
}

func (h *ParkingHandler) Autocomplete(c *gin.Context) {
	query := c.Query("query")
	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "query is required"})
		return
	}

	results, err := h.discoveryUC.Autocomplete(c.Request.Context(), query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Map to spec format
	type autocompleteResp struct {
		ID          string `json:"id"`
		Description string `json:"description"`
	}
	resp := make([]autocompleteResp, len(results))
	for i, p := range results {
		resp[i] = autocompleteResp{
			ID:          p.ID.String(),
			Description: p.Name,
		}
	}

	c.JSON(http.StatusOK, resp)
}

func (h *ParkingHandler) GetByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id format"})
		return
	}

	parking, err := h.detailsUC.GetParkingDetails(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "parking not found"})
		return
	}

	c.JSON(http.StatusOK, parking)
}

func (h *ParkingHandler) GetSpots(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id format"})
		return
	}

	isAvailableStr := c.DefaultQuery("is_available", "true")
	isAvailable, _ := strconv.ParseBool(isAvailableStr)
	size := c.Query("size")

	spots, err := h.detailsUC.GetParkingSpots(c.Request.Context(), id, isAvailable, size)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, spots)
}

func (h *ParkingHandler) GetAmenities(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id format"})
		return
	}

	amenities, err := h.detailsUC.GetParkingAmenities(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, amenities)
}
