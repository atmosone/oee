package projections

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/atmosone/cqrs"
	"github.com/atmosone/oee/internal/domain/equipment"
	"github.com/atmosone/oee/internal/domain/intervals"
	"github.com/atmosone/oee/internal/domain/qualification"
	"github.com/atmosone/oee/internal/domain/workshifts"
	"github.com/atmosone/oee/internal/views"
)

var ErrTimelineNotFound = errors.New("timeline not found")

type TimelineProjectionStore interface {
	CreateTimelineGroup(context.Context, views.TimelineGroup) error
	CreateTimelineWithItems(context.Context, views.Timeline, []views.TimelineItem) error
	UpdateTimelineWithItems(context.Context, string, func(*views.Timeline, []*views.TimelineItem)) error
	CreateTimelineItem(context.Context, func(views.Timeline) views.TimelineItem) error
	UpdateTimelineItems(context.Context, string, func([]*views.TimelineItem)) error
}

type TimelineProjection struct {
	mu     sync.Mutex
	cache  map[string]views.TimelineItem
	store  TimelineProjectionStore
	logger *slog.Logger
}

func NewTimelineProjection(logger *slog.Logger, store TimelineProjectionStore) *TimelineProjection {
	return &TimelineProjection{
		mu:     sync.Mutex{},
		cache:  make(map[string]views.TimelineItem),
		store:  store,
		logger: logger,
	}
}

// HandleEvent implements [cqrs.Projection].
func (p *TimelineProjection) HandleEvent(ctx context.Context, e cqrs.Event) {
	switch event := e.(type) {
	case equipment.CreatedEvent:
		p.OnEquipmentCreated(ctx, event)
	case workshifts.StartedEvent:
		p.OnWorkshiftStarted(ctx, event)
	case workshifts.FinishedEvent:
		p.OnWorkshiftFinished(ctx, event)
	case intervals.StartedEvent:
		p.OnIntervalStarted(ctx, event)
	case intervals.FinishedEvent:
		p.OnIntervalFinished(ctx, event)
	case qualification.DowntimeQualifiedEvent:
		p.OnDowntimeQualified(ctx, event)
	}
}

// Types implements [cqrs.Projection].
func (p *TimelineProjection) Types() []cqrs.EventType {
	return []cqrs.EventType{
		equipment.EventTypeCreated,
		workshifts.EventTypeStarted,
		workshifts.EventTypeFinished,
		intervals.EventTypeStarted,
		intervals.EventTypeFinished,
		qualification.EventTypeDowntimeQualified,
	}
}

func (p *TimelineProjection) OnEquipmentCreated(ctx context.Context, event equipment.CreatedEvent) {
	const op = "projections.TimelineProjection.OnEquipmentCreated"
	log := p.logger.With(slog.String("op", op),
		slog.String("event_type", event.Type().String()),
		slog.String("equipment_id", event.ID),
	)
	if err := p.store.CreateTimelineGroup(ctx, views.TimelineGroup{
		ID:        event.ID,
		ClassName: event.Category,
		Content:   event.Name,
	}); err != nil {
		log.ErrorContext(ctx, `failed to create timeline group`,
			slog.Any("error", err),
		)
		return
	}
	log.DebugContext(ctx, `timeline group created`)
}

func (p *TimelineProjection) OnWorkshiftStarted(ctx context.Context, event workshifts.StartedEvent) {
	const op = "projections.TimelineProjection.OnWorkshiftStarted"
	log := p.logger.With(slog.String("op", op),
		slog.String("event_type", event.Type().String()),
		slog.String("workshift_id", event.ID),
	)
	p.mu.Lock()
	defer p.mu.Unlock()
	timeline := views.Timeline{
		ID:    event.ID,
		Start: event.StartedAt,
	}
	var items []views.TimelineItem
	for _, item := range p.cache {
		item.Start = event.StartedAt
		item.TimelineID = event.ID
		item.Content = "-"
		items = append(items, item)
	}
	if err := p.store.CreateTimelineWithItems(ctx, timeline, items); err != nil {
		log.ErrorContext(ctx, "failed to create timeline with items",
			slog.Any("error", err),
		)
		return
	}
	p.cache = make(map[string]views.TimelineItem)
	log.DebugContext(ctx, `timeline with items created`)
}

func (p *TimelineProjection) OnWorkshiftFinished(ctx context.Context, event workshifts.FinishedEvent) {
	const op = "projections.TimelineProjection.OnWorkshiftFinished"
	log := p.logger.With(slog.String("op", op),
		slog.String("event_type", event.Type().String()),
		slog.String("workshift_id", event.ID),
	)
	var trimmed []views.TimelineItem
	if err := p.store.UpdateTimelineWithItems(ctx, event.ID, func(timeline *views.Timeline, items []*views.TimelineItem) {
		timeline.End = event.FinishedAt
		for _, item := range items {
			if item.End.After(event.FinishedAt) || item.End.IsZero() {
				trimmed = append(trimmed, views.TimelineItem{
					ID:        item.ID,
					GroupID:   item.GroupID,
					ClassName: item.ClassName,
					Start:     event.FinishedAt,
				})
				item.End = event.FinishedAt
				item.Content = item.End.Sub(item.Start).Truncate(time.Second).String()
			}
		}
	}); err != nil {
		log.ErrorContext(ctx, `failed to update timeline with items`,
			slog.Any("error", err),
		)
		return
	}
	log.DebugContext(ctx, "timeline with items updated")
	if len(trimmed) == 0 {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, item := range trimmed {
		p.cache[item.ID] = item
	}
}

func (p *TimelineProjection) OnIntervalStarted(ctx context.Context, event intervals.StartedEvent) {
	const op = "projections.TimelineProjection.OnIntervalStarted"
	log := p.logger.With(slog.String("op", op),
		slog.String("event_type", event.Type().String()),
		slog.String("interval_id", event.ID),
	)
	if err := p.store.CreateTimelineItem(ctx, func(timeline views.Timeline) views.TimelineItem {
		item := views.TimelineItem{
			ID:         event.ID,
			TimelineID: timeline.ID,
			GroupID:    event.EquipmentID,
			ClassName:  event.Category,
			Start:      event.StartedAt,
			Content:    "-",
		}
		return item
	}); err != nil {
		if errors.Is(err, ErrTimelineNotFound) {
			p.mu.Lock()
			defer p.mu.Unlock()
			p.cache[event.ID] = views.TimelineItem{
				ID:        event.ID,
				GroupID:   event.EquipmentID,
				ClassName: event.Category,
				Start:     event.StartedAt,
			}
			log.DebugContext(ctx, "timeline item saved in projection runtime")
			return
		}
		log.ErrorContext(ctx, `failed to create timeline item`,
			slog.Any("error", err))
		return
	}
	log.DebugContext(ctx, "timeline item created")
}

func (p *TimelineProjection) OnIntervalFinished(ctx context.Context, event intervals.FinishedEvent) {
	const op = "projections.TimelineProjection.OnIntervalFinished"
	log := p.logger.With(slog.String("op", op),
		slog.String("event_type", event.Type().String()),
		slog.String("interval_id", event.ID),
	)
	p.mu.Lock()
	defer p.mu.Unlock()
	if _, ok := p.cache[event.ID]; ok {
		delete(p.cache, event.ID)
		log.DebugContext(ctx, `item removed from projection runtime`)
		return
	}
	if err := p.store.UpdateTimelineItems(ctx, event.ID, func(items []*views.TimelineItem) {
		for _, item := range items {
			if item.End.IsZero() {
				item.End = event.FinishedAt
				item.Content = item.End.Sub(item.Start).Truncate(time.Second).String()
			}
		}
	}); err != nil {
		log.ErrorContext(ctx, "failed to update timeline items",
			slog.Any("error", err),
		)
		return
	}
	log.DebugContext(ctx, "timeline items updated")
}

func (p *TimelineProjection) OnDowntimeQualified(ctx context.Context, event qualification.DowntimeQualifiedEvent) {
	const op = "projections.TimelineProjection.OnDowntimeQualified"
	log := p.logger.With(slog.String("op", op),
		slog.String("event_type", event.Type().String()),
		slog.String("interval_id", event.DowntimeID),
	)
	if err := p.store.UpdateTimelineItems(ctx, event.DowntimeID, func(items []*views.TimelineItem) {
		for _, item := range items {
			item.ClassName += " " + event.Modification
		}
	}); err != nil {
		log.ErrorContext(ctx, "failed to update timeline items",
			slog.Any("error", err),
		)
		return
	}
	log.DebugContext(ctx, "timeline items updated")
}
