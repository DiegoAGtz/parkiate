package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/diegoagtz/parking/services/parking/application"
	"github.com/diegoagtz/parking/services/parking/domain"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type mockParkingRepository struct {
	domain.ParkingRepository
	listParams domain.ListParams
	listCalled bool
}

type mockReservationVerifier struct{}

func (m *mockReservationVerifier) VerifyOwnership(_ context.Context, _, _ uuid.UUID) error {
	return nil
}

func (m *mockParkingRepository) List(ctx context.Context, params domain.ListParams) (*domain.PagedResult[*domain.Parking], error) {
	m.listCalled = true
	m.listParams = params
	return &domain.PagedResult[*domain.Parking]{}, nil
}

func TestListHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	repo := &mockParkingRepository{}
	discoveryUC := application.NewDiscoveryUseCase(repo)
	listRatingsUC := application.NewListRatingsUseCase(repo)
	getRatingUC := application.NewGetRatingUseCase(repo)
	createRatingUC := application.NewCreateRatingUseCase(repo, &mockReservationVerifier{})
	h := NewParkingHandler(discoveryUC, nil, nil, listRatingsUC, getRatingUC, createRatingUC)

	t.Run("no params returns all parkings sorted by name", func(t *testing.T) {
		repo.listCalled = false

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("GET", "/api/v1/parkings", nil)

		h.List(c)

		if w.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", w.Code)
		}
		if !repo.listCalled {
			t.Error("expected List to be called on repo")
		}
		if repo.listParams.Lat != nil || repo.listParams.Lng != nil {
			t.Error("expected no coordinates")
		}
		if repo.listParams.Page != 1 {
			t.Errorf("expected default page 1, got %d", repo.listParams.Page)
		}
		if repo.listParams.Limit != 20 {
			t.Errorf("expected default limit 20, got %d", repo.listParams.Limit)
		}
	})

	t.Run("query param is forwarded", func(t *testing.T) {
		repo.listCalled = false

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("GET", "/api/v1/parkings?query=test&page=2&limit=10", nil)

		h.List(c)

		if w.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", w.Code)
		}
		if repo.listParams.Query != "test" {
			t.Errorf("expected query 'test', got %s", repo.listParams.Query)
		}
		if repo.listParams.Page != 2 {
			t.Errorf("expected page 2, got %d", repo.listParams.Page)
		}
		if repo.listParams.Limit != 10 {
			t.Errorf("expected limit 10, got %d", repo.listParams.Limit)
		}
	})

	t.Run("lat and lng switch to nearby mode", func(t *testing.T) {
		repo.listCalled = false

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("GET", "/api/v1/parkings?lat=19.4326&lng=-99.1332&radius_km=10", nil)

		h.List(c)

		if w.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", w.Code)
		}
		if repo.listParams.Lat == nil || repo.listParams.Lng == nil {
			t.Error("expected coordinates to be set")
		}
		if repo.listParams.RadiusKm != 10.0 {
			t.Errorf("expected radius 10, got %f", repo.listParams.RadiusKm)
		}
	})
}
