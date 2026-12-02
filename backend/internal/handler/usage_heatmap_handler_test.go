package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/pkg/usagestats"
	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type userUsageHeatmapRepoStub struct {
	service.UsageLogRepository
	query  usagestats.UsageHeatmapQuery
	result *usagestats.UsageHeatmapResponse
	err    error
	calls  int
}

func (r *userUsageHeatmapRepoStub) GetUsageHeatmap(_ context.Context, query usagestats.UsageHeatmapQuery) (*usagestats.UsageHeatmapResponse, error) {
	r.calls++
	r.query = query
	return r.result, r.err
}

func newUserUsageHeatmapTestRouter(repo *userUsageHeatmapRepoStub, userID int64) *gin.Engine {
	gin.SetMode(gin.TestMode)
	usageService := service.NewUsageService(repo, nil, nil, nil)
	handler := NewUsageHandler(usageService, nil, nil, nil, nil)
	router := gin.New()
	router.Use(func(c *gin.Context) {
		if userID > 0 {
			c.Set(string(middleware2.ContextKeyUser), middleware2.AuthSubject{UserID: userID})
		}
		c.Next()
	})
	router.GET("/usage/dashboard/heatmap", handler.DashboardHeatmap)
	return router
}

func TestUserGetUsageHeatmapIsScopedToAuthenticatedUser(t *testing.T) {
	repo := &userUsageHeatmapRepoStub{result: &usagestats.UsageHeatmapResponse{
		Timezone:        "Asia/Shanghai",
		StartDate:       "2026-11-29",
		EndDate:         "2026-12-02",
		TotalRequests:   580,
		TotalActualCost: 101.438483,
		Days:            []usagestats.UsageHeatmapDay{},
	}}
	router := newUserUsageHeatmapTestRouter(repo, 42)

	req := httptest.NewRequest(http.MethodGet,
		"/usage/dashboard/heatmap?start_date=2026-11-29&end_date=2026-12-02&timezone=Asia/Shanghai&model=gpt-5", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, 1, repo.calls)
	require.Equal(t, int64(42), repo.query.Filters.UserID)
	require.Zero(t, repo.query.Filters.AccountID)
	require.Equal(t, "Asia/Shanghai", repo.query.Timezone)

	var envelope struct {
		Code int                             `json:"code"`
		Data usagestats.UsageHeatmapResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &envelope))
	require.Equal(t, 0, envelope.Code)
	require.Equal(t, int64(580), envelope.Data.TotalRequests)
	require.NotContains(t, rec.Body.String(), "account_id")
}

func TestUserGetUsageHeatmapRejectsIdentityOverrides(t *testing.T) {
	for _, query := range []string{"user_id=7", "account_id=9"} {
		t.Run(query, func(t *testing.T) {
			repo := &userUsageHeatmapRepoStub{result: &usagestats.UsageHeatmapResponse{}}
			router := newUserUsageHeatmapTestRouter(repo, 42)
			req := httptest.NewRequest(http.MethodGet, "/usage/dashboard/heatmap?"+query, nil)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			require.Equal(t, http.StatusForbidden, rec.Code)
			require.Zero(t, repo.calls)
			require.NotContains(t, rec.Body.String(), "101.438483")
		})
	}
}

func TestUserGetUsageHeatmapRequiresAuthentication(t *testing.T) {
	repo := &userUsageHeatmapRepoStub{result: &usagestats.UsageHeatmapResponse{}}
	router := newUserUsageHeatmapTestRouter(repo, 0)

	req := httptest.NewRequest(http.MethodGet, "/usage/dashboard/heatmap", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusUnauthorized, rec.Code)
	require.Zero(t, repo.calls)
}
