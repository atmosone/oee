package projections

import (
	"context"
	"log/slog"

	"github.com/atmosone/cqrs"
	"github.com/atmosone/oee/internal/domain/intervals"
	"github.com/atmosone/oee/internal/domain/workshifts"
	"github.com/atmosone/oee/internal/views/allocations"
)

type WorkshiftAllocationsStore interface {
	ForActiveIntervals(ctx context.Context, allocate func([]allocations.Interval) []allocations.Allocation) error
	ForActiveWorkshift(ctx context.Context, allocate func(allocations.Workshift) allocations.Allocation) error
	ForWorkshiftIntervals(ctx context.Context, workshiftID string, allocate func([]allocations.Interval) []allocations.Allocation) error
	ForIntervalWorkshifts(ctx context.Context, intervalID string, allocate func([]allocations.Workshift) []allocations.Allocation) error
}

type WorkshiftAllocationsProjection struct {
	logger *slog.Logger
	store  WorkshiftAllocationsStore
}

func (p *WorkshiftAllocationsProjection) OnWorkshiftStarted(ctx context.Context, event workshifts.StartedEvent) {
	const op = "projections.workshift_allocations.WorkshiftAllocationsProjection.OnWorkshiftStarted"
	if err := p.store.ForActiveIntervals(ctx, func(intervals []allocations.Interval) []allocations.Allocation {
		res := make([]allocations.Allocation, len(intervals))
		for i, interval := range intervals {
			res[i] = allocations.Allocation{
				WorkshiftID: event.ID,
				IntervalID:  interval.ID,
				Allocation:  0,
			}
		}
		return res
	}); err != nil {
		p.logger.ErrorContext(ctx, `failed to allocate for active intervals`,
			slog.String("op", op),
			slog.String("event_type", event.Type().String()),
			slog.String("workshift_id", event.ID),
			slog.Any("error", err),
		)
	}
}

func (p *WorkshiftAllocationsProjection) OnWorkshiftFinished(ctx context.Context, event workshifts.FinishedEvent) {
	const op = "projections.workshift_allocations.WorkshiftAllocationsProjection.OnWorkshiftFinished"
	workshift := allocations.Workshift{
		ID: event.ID,
		Timeframe: allocations.Timeframe{
			StartedAt:  event.FinishedAt.Add(-1 * event.Duration),
			FinishedAt: event.FinishedAt,
		},
	}
	if err := p.store.ForWorkshiftIntervals(ctx, event.ID, func(intervals []allocations.Interval) []allocations.Allocation {
		res := make([]allocations.Allocation, len(intervals))
		for i, interval := range intervals {
			res[i] = allocations.Allocation{
				WorkshiftID: workshift.ID,
				IntervalID:  interval.ID,
				Allocation:  workshift.Allocation(event.FinishedAt, interval.Timeframe),
			}
		}
		return res
	}); err != nil {
		p.logger.ErrorContext(ctx, `failed to allocate for workshift intervals`,
			slog.String("op", op),
			slog.String("event_type", event.Type().String()),
			slog.String("workshift_id", event.ID),
			slog.Any("error", err),
		)
	}
}

func (p *WorkshiftAllocationsProjection) OnIntervalStarted(ctx context.Context, event intervals.StartedEvent) {
	const op = "projections.workshift_allocations.WorkshiftAllocationsProjection.OnIntervalStarted"
	if err := p.store.ForActiveWorkshift(ctx, func(w allocations.Workshift) allocations.Allocation {
		return allocations.Allocation{
			WorkshiftID: w.ID,
			IntervalID:  event.ID,
			Allocation:  0,
		}
	}); err != nil {
		p.logger.ErrorContext(ctx, `failed to allocate for active workshift`,
			slog.String("op", op),
			slog.String("event_type", event.Type().String()),
			slog.String("interval_id", event.ID),
			slog.Any("error", err),
		)
	}
}

func (p *WorkshiftAllocationsProjection) OnIntervalFinished(ctx context.Context, event intervals.FinishedEvent) {
	const op = "projections.workshift_allocations.WorkshiftAllocationsProjection.OnIntervalFinished"
	interval := allocations.Interval{
		ID: event.ID,
		Timeframe: allocations.Timeframe{
			StartedAt:  event.FinishedAt.Add(-1 * event.Duration),
			FinishedAt: event.FinishedAt,
		},
	}
	if err := p.store.ForIntervalWorkshifts(ctx, event.ID, func(workshifts []allocations.Workshift) []allocations.Allocation {
		res := make([]allocations.Allocation, len(workshifts))
		for i, workshift := range workshifts {
			res[i] = allocations.Allocation{
				WorkshiftID: workshift.ID,
				IntervalID:  interval.ID,
				Allocation:  workshift.Allocation(event.FinishedAt, interval.Timeframe),
			}
		}
		return res
	}); err != nil {
		p.logger.ErrorContext(ctx, `failed to allocate for interval workshifts`,
			slog.String("op", op),
			slog.String("event_type", event.Type().String()),
			slog.String("interval_id", event.ID),
			slog.Any("error", err),
		)
	}
}

// HandleEvent implements [cqrs.Projection].
func (p *WorkshiftAllocationsProjection) HandleEvent(ctx context.Context, e cqrs.Event) {
	switch event := e.(type) {
	case workshifts.StartedEvent:
		p.OnWorkshiftStarted(ctx, event)
	case workshifts.FinishedEvent:
		p.OnWorkshiftFinished(ctx, event)
	case intervals.StartedEvent:
		p.OnIntervalStarted(ctx, event)
	case intervals.FinishedEvent:
		p.OnIntervalFinished(ctx, event)
	}
}

// Types implements [cqrs.Projection].
func (p *WorkshiftAllocationsProjection) Types() []cqrs.EventType {
	return []cqrs.EventType{
		workshifts.EventTypeStarted,
		workshifts.EventTypeFinished,
		intervals.EventTypeStarted,
		intervals.EventTypeFinished,
	}
}

func NewWorkshiftAllocationsProjection(
	logger *slog.Logger,
	store WorkshiftAllocationsStore,
) *WorkshiftAllocationsProjection {
	return &WorkshiftAllocationsProjection{
		logger: logger,
		store:  store,
	}
}
