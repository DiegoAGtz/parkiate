package parking

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/diegoagtz/parking/services/parking/adapter/handler"
	"github.com/diegoagtz/parking/services/parking/application"
	"github.com/diegoagtz/parking/services/parking/domain"
	"github.com/gin-gonic/gin"
)

type mockParkingRepository struct {
	domain.ParkingRepository
	searchParams domain.SearchParams
	searchCalled bool
}

func (m *mockParkingRepository) Search(ctx context.Context, params domain.SearchParams) ([]*domain.Parking, error) {
	m.searchCalled = true
	m.searchParams = params
	return []*domain.Parking{}, nil
}

func TestSearchHandler_OptionalQuery(t *testing.T) {
	gin.SetMode(gin.TestMode)

	repo := &mockParkingRepository{}
	discoveryUC := application.NewDiscoveryUseCase(repo)
	h := handler.NewParkingHandler(discoveryUC, nil)

	t.Run("search without query should not return 400", func(t *testing.T) {
		repo.searchCalled = false
		
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("GET", "/v1/parking/search", nil)

		h.Search(c)

		if w.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", w.Code)
		}

		if !repo.searchCalled {
			t.Error("expected Search to be called on repo")
		}

		if repo.searchParams.Query != "" {
			t.Errorf("expected empty query, got %s", repo.searchParams.Query)
		}

		if repo.searchParams.Page != 1 {
			t.Errorf("expected default page 1, got %d", repo.searchParams.Page)
		}

		if repo.searchParams.Limit != 20 {
			t.Errorf("expected default limit 20, got %d", repo.searchParams.Limit)
		}
	})

	t.Run("search with query should pass query to repo", func(t *testing.T) {
		repo.searchCalled = false
		
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("GET", "/v1/parking/search?query=test&page=2&limit=10", nil)

		h.Search(c)

		if w.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", w.Code)
		}

		if repo.searchParams.Query != "test" {
			t.Errorf("expected query 'test', got %s", repo.searchParams.Query)
		}

		if repo.searchParams.Page != 2 {
			t.Errorf("expected page 2, got %d", repo.searchParams.Page)
		}

		if repo.searchParams.Limit != 10 {
			t.Errorf("expected limit 10, got %d", repo.searchParams.Limit)
		}
	})
}
