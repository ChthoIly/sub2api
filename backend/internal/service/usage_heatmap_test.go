package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/usagestats"
	"github.com/stretchr/testify/require"
)

type usageHeatmapRepoStub struct {
	UsageLogRepository
	query  usagestats.UsageHeatmapQuery
	result *usagestats.UsageHeatmapResponse
	err    error
	calls  int
}

func (r *usageHeatmapRepoStub) GetUsageHeatmap(_ context.Context, query usagestats.UsageHeatmapQuery) (*usagestats.UsageHeatmapResponse, error) {
	r.calls++
	r.query = query
	return r.result, r.err
}

type unsupportedUsageHeatmapRepoStub struct {
	UsageLogRepository
}

func TestUsageServiceGetUsageHeatmap(t *testing.T) {
	start := time.Date(2026, 11, 29, 0, 0, 0, 0, time.FixedZone("CST", 8*60*60))
	expected := &usagestats.UsageHeatmapResponse{Timezone: "Asia/Shanghai", Days: []usagestats.UsageHeatmapDay{}}
	repo := &usageHeatmapRepoStub{result: expected}
	query := usagestats.UsageHeatmapQuery{
		StartTime: start,
		EndTime:   start.Add(4 * 24 * time.Hour),
		Timezone:  "Asia/Shanghai",
		Filters:   usagestats.UsageLogFilters{UserID: 7, AccountID: 9},
	}

	service := NewUsageService(repo, nil, nil, nil)
	result, err := service.GetUsageHeatmap(context.Background(), query)

	require.NoError(t, err)
	require.Same(t, expected, result)
	require.Equal(t, query, repo.query)
}

func TestUsageServiceGetUserUsageHeatmapForcesIdentity(t *testing.T) {
	start := time.Date(2026, 11, 29, 0, 0, 0, 0, time.UTC)
	repo := &usageHeatmapRepoStub{result: &usagestats.UsageHeatmapResponse{}}
	query := usagestats.UsageHeatmapQuery{
		StartTime: start,
		EndTime:   start.Add(24 * time.Hour),
		Timezone:  "UTC",
		Filters: usagestats.UsageLogFilters{
			UserID:    999,
			AccountID: 123,
			StartTime: &start,
		},
	}

	service := NewUsageService(repo, nil, nil, nil)
	_, err := service.GetUserUsageHeatmap(context.Background(), 42, query)

	require.NoError(t, err)
	require.Equal(t, int64(42), repo.query.Filters.UserID)
	require.Zero(t, repo.query.Filters.AccountID)
	require.Nil(t, repo.query.Filters.StartTime)
	require.Nil(t, repo.query.Filters.EndTime)
}

func TestUsageServiceGetUserUsageHeatmapRequiresUser(t *testing.T) {
	repo := &usageHeatmapRepoStub{result: &usagestats.UsageHeatmapResponse{}}
	service := NewUsageService(repo, nil, nil, nil)

	_, err := service.GetUserUsageHeatmap(context.Background(), 0, usagestats.UsageHeatmapQuery{})

	require.ErrorIs(t, err, ErrUsageHeatmapRange)
	require.Zero(t, repo.calls)
}

func TestUsageServiceGetUsageHeatmapRejectsOversizedRange(t *testing.T) {
	repo := &usageHeatmapRepoStub{result: &usagestats.UsageHeatmapResponse{}}
	service := NewUsageService(repo, nil, nil, nil)
	start := time.Now()

	_, err := service.GetUsageHeatmap(context.Background(), usagestats.UsageHeatmapQuery{
		StartTime: start,
		EndTime:   start.Add(93 * 24 * time.Hour),
		Timezone:  "UTC",
	})

	require.ErrorIs(t, err, ErrUsageHeatmapRange)
	require.Zero(t, repo.calls)
}

func TestUsageServiceGetUsageHeatmapUnsupportedRepository(t *testing.T) {
	service := NewUsageService(&unsupportedUsageHeatmapRepoStub{}, nil, nil, nil)
	start := time.Now()

	_, err := service.GetUsageHeatmap(context.Background(), usagestats.UsageHeatmapQuery{
		StartTime: start,
		EndTime:   start.Add(time.Hour),
		Timezone:  "UTC",
	})

	require.True(t, errors.Is(err, ErrUsageHeatmapUnsupported))
}
