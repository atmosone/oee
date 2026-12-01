package queries

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/atmosone/cqrs"
	"github.com/atmosone/oee/internal/views"
)

var (
	ErrNotFound         = errors.New("queries: not found")
	ErrValidationFailed = errors.New("queries: validation failed")
)

const QueryTypeTimeline = cqrs.QueryType("timeline")

type TimelineQuery struct {
	TimelineID string
	GroupIDs   []string
}

func (q TimelineQuery) Type() cqrs.QueryType {
	return QueryTypeTimeline
}

type TimelineResult struct {
	Min    time.Time             `json:"min"`
	Max    time.Time             `json:"max"`
	Groups []views.TimelineGroup `json:"groups"`
	Items  []views.TimelineItem  `json:"items"`
}

type TimelineStore interface {
	Timeline(ctx context.Context, timelineID string) (views.Timeline, error)
	TimelineGroups(ctx context.Context, groupIDs []string) ([]views.TimelineGroup, error)
	TimelineItems(ctx context.Context, timelineID string, groupIDs []string) ([]views.TimelineItem, error)
}

func Timeline(store TimelineStore) cqrs.QueryHandlerFunc {
	return func(ctx context.Context, q cqrs.Query) (cqrs.Result, error) {
		query := q.(TimelineQuery)
		if query.TimelineID == "" {
			return nil, fmt.Errorf("%w (timeline id required)", ErrValidationFailed)
		}
		now := time.Now()
		result := &TimelineResult{
			Groups: make([]views.TimelineGroup, 0),
			Items:  make([]views.TimelineItem, 0),
		}
		// Fetch timeline
		timeline, err := store.Timeline(ctx, query.TimelineID)
		if err != nil {
			return nil, err
		}
		// Set timeline window
		result.Min = timeline.Start
		if timeline.End.IsZero() {
			result.Max = now
		} else {
			result.Max = timeline.End
		}
		if len(query.GroupIDs) == 0 {
			return result, nil
		}
		// Fetch groups
		if result.Groups, err = store.TimelineGroups(ctx, query.GroupIDs); err != nil {
			return nil, err
		}
		// Fetch items
		if result.Items, err = store.TimelineItems(ctx, query.TimelineID, query.GroupIDs); err != nil {
			return nil, err
		}
		for i := range result.Items {
			if result.Items[i].End.IsZero() {
				result.Items[i].End = now
			}
		}
		return result, nil
	}
}
