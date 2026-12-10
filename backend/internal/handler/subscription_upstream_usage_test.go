package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type upstreamUsageSubscriptionRepo struct {
	service.UserSubscriptionRepository
	subs []service.UserSubscription
}

func (r *upstreamUsageSubscriptionRepo) ListActiveByUserID(context.Context, int64) ([]service.UserSubscription, error) {
	return r.subs, nil
}

func (r *upstreamUsageSubscriptionRepo) ListByUserID(context.Context, int64) ([]service.UserSubscription, error) {
	return r.subs, nil
}

type upstreamUsageLimitRepo struct {
	service.ClaudeSubscriptionLimitRepository
	boundByGroup map[int64][]service.ClaudeSubscriptionBoundAccountDetail
}

func (r *upstreamUsageLimitRepo) ListBoundAccountsByGroupIDs(_ context.Context, groupIDs []int64) (map[int64][]service.ClaudeSubscriptionBoundAccountDetail, error) {
	out := make(map[int64][]service.ClaudeSubscriptionBoundAccountDetail, len(groupIDs))
	for _, groupID := range groupIDs {
		if bound, ok := r.boundByGroup[groupID]; ok {
			out[groupID] = bound
		}
	}
	return out, nil
}

func TestSubscriptionHandlerGetUpstreamUsageOnlyReturnsUniqueSourcePercentages(t *testing.T) {
	gin.SetMode(gin.TestMode)

	fiveHour := 7.0
	sevenDay := 78.0
	reset5h := time.Unix(1_800_100_000, 0).UTC()
	reset7d := time.Unix(1_800_500_000, 0).UTC()
	limitRepo := &upstreamUsageLimitRepo{boundByGroup: map[int64][]service.ClaudeSubscriptionBoundAccountDetail{
		11: {{
			ClaudeSubscriptionBoundAccount: service.ClaudeSubscriptionBoundAccount{
				ID:       101,
				Name:     "private-source",
				Email:    "private@example.com",
				Platform: service.PlatformAnthropic,
				Type:     service.AccountTypeOAuth,
			},
			FiveHourUtilizationPercent: &fiveHour,
			SevenDayUtilizationPercent: &sevenDay,
			FiveHourResetsAt:           &reset5h,
			SevenDayResetsAt:           &reset7d,
		}},
		22: {
			{ClaudeSubscriptionBoundAccount: service.ClaudeSubscriptionBoundAccount{ID: 201, Platform: service.PlatformAnthropic, Type: service.AccountTypeOAuth}},
			{ClaudeSubscriptionBoundAccount: service.ClaudeSubscriptionBoundAccount{ID: 202, Platform: service.PlatformAnthropic, Type: service.AccountTypeOAuth}},
		},
	}}
	upstreamService := service.NewClaudeSubscriptionLimitService(limitRepo, nil, nil)
	subscriptionService := service.NewSubscriptionService(nil, &upstreamUsageSubscriptionRepo{subs: []service.UserSubscription{
		{ID: 1, UserID: 7, GroupID: 11},
		{ID: 2, UserID: 7, GroupID: 22},
	}}, nil, nil, nil)
	h := NewSubscriptionHandler(subscriptionService, upstreamService)

	router := gin.New()
	router.GET("/subscriptions/upstream-usage", func(c *gin.Context) {
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 7})
		h.GetUpstreamUsage(c)
	})

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/subscriptions/upstream-usage", nil)
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	var body struct {
		Data []service.SubscriptionUpstreamUsage `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	require.Len(t, body.Data, 1)
	require.Equal(t, int64(11), body.Data[0].GroupID)
	require.NotNil(t, body.Data[0].FiveHour)
	require.InDelta(t, 7, body.Data[0].FiveHour.UtilizationPercent, 1e-9)
	require.Equal(t, reset5h, *body.Data[0].FiveHour.ResetsAt)
	require.NotNil(t, body.Data[0].SevenDay)
	require.InDelta(t, 78, body.Data[0].SevenDay.UtilizationPercent, 1e-9)
	require.Equal(t, reset7d, *body.Data[0].SevenDay.ResetsAt)
	require.NotContains(t, rec.Body.String(), "private-source")
	require.NotContains(t, rec.Body.String(), "private@example.com")
}

func TestSubscriptionHandlerGetUpstreamUsageRequiresAuth(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := NewSubscriptionHandler(nil, nil)
	router := gin.New()
	router.GET("/subscriptions/upstream-usage", h.GetUpstreamUsage)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/subscriptions/upstream-usage", nil)
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusUnauthorized, rec.Code)
	require.True(t, strings.Contains(rec.Body.String(), "User not found in context"))
}

var _ service.UserSubscriptionRepository = (*upstreamUsageSubscriptionRepo)(nil)
