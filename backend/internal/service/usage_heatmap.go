package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/usagestats"
)

const maxUsageHeatmapRange = 92 * 24 * time.Hour

var (
	ErrUsageHeatmapUnsupported = errors.New("usage heatmap is not supported by the usage log repository")
	ErrUsageHeatmapRange       = errors.New("usage heatmap range is invalid")
)

// UsageHeatmapRepository is an optional extension to UsageLogRepository. It is
// kept separate so existing usage repository test doubles do not need to grow a
// new method.
type UsageHeatmapRepository interface {
	GetUsageHeatmap(ctx context.Context, query usagestats.UsageHeatmapQuery) (*usagestats.UsageHeatmapResponse, error)
}

func validateUsageHeatmapQuery(query usagestats.UsageHeatmapQuery) error {
	if !query.EndTime.After(query.StartTime) {
		return fmt.Errorf("%w: end time must be after start time", ErrUsageHeatmapRange)
	}
	if query.EndTime.Sub(query.StartTime) > maxUsageHeatmapRange {
		return fmt.Errorf("%w: maximum range is 92 days", ErrUsageHeatmapRange)
	}
	if strings.TrimSpace(query.Timezone) == "" {
		return fmt.Errorf("%w: timezone is required", ErrUsageHeatmapRange)
	}
	if query.Filters.UserID < 0 || query.Filters.AccountID < 0 {
		return fmt.Errorf("%w: identity filters must be non-negative", ErrUsageHeatmapRange)
	}
	return nil
}

// GetUsageHeatmap is the admin-scoped aggregation entry point. Callers must
// already be authorized for the selected user/account filters.
func (s *UsageService) GetUsageHeatmap(ctx context.Context, query usagestats.UsageHeatmapQuery) (*usagestats.UsageHeatmapResponse, error) {
	if err := validateUsageHeatmapQuery(query); err != nil {
		return nil, err
	}
	repo, ok := s.usageRepo.(UsageHeatmapRepository)
	if !ok {
		return nil, fmt.Errorf("%w (%T)", ErrUsageHeatmapUnsupported, s.usageRepo)
	}
	result, err := repo.GetUsageHeatmap(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("get usage heatmap: %w", err)
	}
	if result == nil {
		return nil, errors.New("get usage heatmap: repository returned nil response")
	}
	return result, nil
}

// GetUserUsageHeatmap is the defense-in-depth user-scoped entry point. It
// overwrites every identity selector with the authenticated user ID, so a bug in
// a handler can never turn this path into a cross-user or account-scoped read.
func (s *UsageService) GetUserUsageHeatmap(ctx context.Context, userID int64, query usagestats.UsageHeatmapQuery) (*usagestats.UsageHeatmapResponse, error) {
	if userID <= 0 {
		return nil, fmt.Errorf("%w: authenticated user is required", ErrUsageHeatmapRange)
	}
	query.Filters.UserID = userID
	query.Filters.AccountID = 0
	query.Filters.StartTime = nil
	query.Filters.EndTime = nil
	return s.GetUsageHeatmap(ctx, query)
}
