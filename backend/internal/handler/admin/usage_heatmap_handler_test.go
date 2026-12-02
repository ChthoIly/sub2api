package admin

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/pkg/usagestats"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type adminUsageHeatmapRepoStub struct {
	service.UsageLogRepository
	query  usagestats.UsageHeatmapQuery
	result *usagestats.UsageHeatmapResponse
	err    error
	calls  int
}

func (r *adminUsageHeatmapRepoStub) GetUsageHeatmap(_ context.Context, query usagestats.UsageHeatmapQuery) (*usagestats.UsageHeatmapResponse, error) {
	r.calls++
	r.query = query
	return r.result, r.err
}

func newAdminUsageHeatmapTestRouter(repo *adminUsageHeatmapRepoStub) *gin.Engine {
	gin.SetMode(gin.TestMode)
	usageService := service.NewUsageService(repo, nil, nil, nil)
	handler := NewUsageHandler(usageService, nil, nil, nil)
	router := gin.New()
	router.GET("/admin/usage/heatmap", handler.GetHeatmap)
	return router
}

func TestAdminGetUsageHeatmapUsesSelectedIdentityAndFilters(t *testing.T) {
	repo := &adminUsageHeatmapRepoStub{result: &usagestats.UsageHeatmapResponse{
		Timezone:        "Asia/Shanghai",
		StartDate:       "2026-11-29",
		EndDate:         "2026-12-02",
		TotalRequests:   580,
		TotalActualCost: 101.438483,
		Days:            []usagestats.UsageHeatmapDay{},
	}}
	router := newAdminUsageHeatmapTestRouter(repo)

	req := httptest.NewRequest(http.MethodGet,
		"/admin/usage/heatmap?start_date=2026-11-29&end_date=2026-12-02&timezone=Asia/Shanghai&user_id=6&account_id=9&api_key_id=3&group_id=2&model=gpt-5&request_type=stream&native_compaction_v2=true&billing_type=1&billing_mode=token&upstream_model_mismatch=true", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, 1, repo.calls)
	require.Equal(t, int64(6), repo.query.Filters.UserID)
	require.Equal(t, int64(9), repo.query.Filters.AccountID)
	require.Equal(t, int64(3), repo.query.Filters.APIKeyID)
	require.Equal(t, int64(2), repo.query.Filters.GroupID)
	require.Equal(t, "gpt-5", repo.query.Filters.Model)
	require.Equal(t, usagestats.ModelSourceRequested, repo.query.Filters.ModelFilterSource)
	require.NotNil(t, repo.query.Filters.RequestType)
	require.Equal(t, int16(2), *repo.query.Filters.RequestType)
	require.NotNil(t, repo.query.Filters.NativeCompactionV2)
	require.True(t, *repo.query.Filters.NativeCompactionV2)
	require.NotNil(t, repo.query.Filters.BillingType)
	require.Equal(t, int8(1), *repo.query.Filters.BillingType)
	require.Equal(t, "token", repo.query.Filters.BillingMode)
	require.NotNil(t, repo.query.Filters.UpstreamModelMismatch)
	require.True(t, *repo.query.Filters.UpstreamModelMismatch)
	require.Equal(t, "Asia/Shanghai", repo.query.Timezone)
	require.Equal(t, "2026-11-29", repo.query.StartTime.Format("2006-01-02"))
	require.Equal(t, "2026-12-03", repo.query.EndTime.Format("2006-01-02"))

	var envelope struct {
		Code int                             `json:"code"`
		Data usagestats.UsageHeatmapResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &envelope))
	require.Equal(t, 0, envelope.Code)
	require.Equal(t, "Asia/Shanghai", envelope.Data.Timezone)
	require.Equal(t, int64(580), envelope.Data.TotalRequests)
	require.InDelta(t, 101.438483, envelope.Data.TotalActualCost, 1e-9)
}

func TestAdminGetUsageHeatmapRejectsInvalidIdentity(t *testing.T) {
	repo := &adminUsageHeatmapRepoStub{result: &usagestats.UsageHeatmapResponse{}}
	router := newAdminUsageHeatmapTestRouter(repo)

	req := httptest.NewRequest(http.MethodGet, "/admin/usage/heatmap?user_id=-1", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.Zero(t, repo.calls)
}

func TestAdminGetUsageHeatmapRejectsOversizedRange(t *testing.T) {
	repo := &adminUsageHeatmapRepoStub{result: &usagestats.UsageHeatmapResponse{}}
	router := newAdminUsageHeatmapTestRouter(repo)

	req := httptest.NewRequest(http.MethodGet,
		"/admin/usage/heatmap?start_date=2026-01-01&end_date=2026-06-01&timezone=Asia/Shanghai", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.Zero(t, repo.calls)
}

func TestAdminGetUsageHeatmapValidatesBooleans(t *testing.T) {
	repo := &adminUsageHeatmapRepoStub{result: &usagestats.UsageHeatmapResponse{}}
	router := newAdminUsageHeatmapTestRouter(repo)

	req := httptest.NewRequest(http.MethodGet,
		"/admin/usage/heatmap?start_date=2026-11-29&end_date=2026-12-02&native_compaction_v2=oops", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.Zero(t, repo.calls)
}
