package postgres

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"time"

	"github.com/atmosone/oee/internal/projections"
	"github.com/atmosone/oee/internal/queries"
	"github.com/atmosone/oee/internal/views"
	"github.com/lib/pq"
)

//go:embed schemas/timelines.sql
var timelineSchema string

func MigrateTimelinesSchema(db *sql.DB) error {
	const op = "adapters.postgres.timelines.MigrateTimelinesSchema"
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback()
	if _, err := tx.Exec(timelineSchema); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

type TimelinesProjectionStore struct {
	db *sql.DB
}

func NewTimelinesProjectionStore(db *sql.DB) *TimelinesProjectionStore {
	return &TimelinesProjectionStore{db: db}
}

// CreateTimelineGroup implements [projections.TimelineProjectionStore].
func (s *TimelinesProjectionStore) CreateTimelineGroup(ctx context.Context, group views.TimelineGroup) error {
	const op = "adapters.postgres.timelines.TimelinesProjectionStore.CreateTimelineGroup"
	if _, err := s.db.ExecContext(ctx,
		`INSERT INTO timelines.groups (id, class_name, content) 
		VALUES ($1, $2, $3);`,
		group.ID, group.ClassName, group.Content,
	); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

// CreateTimelineItem implements [projections.TimelineProjectionStore].
func (s *TimelinesProjectionStore) CreateTimelineItem(ctx context.Context, f func(views.Timeline) views.TimelineItem) error {
	const op = "adapters.postgres.timelines.TimelinesProjectionStore.CreateTimelineItem"
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{
		Isolation: sql.LevelReadCommitted,
		ReadOnly:  false,
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback()
	var timeline views.Timeline
	if err := tx.QueryRowContext(ctx,
		`SELECT id, started_at, finished_at 
		FROM timelines.timelines
		WHERE finished_at = $1`,
		time.Time{},
	).Scan(&timeline.ID, &timeline.Start, &timeline.End); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return projections.ErrTimelineNotFound
		}
		return fmt.Errorf("%s: %w", op, err)
	}
	item := f(timeline)
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO timelines.items (id, timeline_id, group_id, class_name, content, started_at, finished_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7);`,
		item.ID, item.TimelineID, item.GroupID, item.ClassName, item.Content, item.Start, item.End,
	); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

// CreateTimelineWithItems implements [projections.TimelineProjectionStore].
func (s *TimelinesProjectionStore) CreateTimelineWithItems(ctx context.Context, timeline views.Timeline, items []views.TimelineItem) error {
	const op = "adapters.postgres.timelines.TimelinesProjectionStore.CreateTimelineWithItems"
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{
		Isolation: sql.LevelReadCommitted,
		ReadOnly:  false,
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO timelines.timelines (id, started_at, finished_at) 
		VALUES ($1, $2, $3);`,
		timeline.ID, timeline.Start, timeline.End,
	); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	for _, item := range items {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO timelines.items (id, timeline_id, group_id, class_name, content, started_at, finished_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7);`,
			item.ID, item.TimelineID, item.GroupID, item.ClassName, item.Content, item.Start, item.End,
		); err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

// UpdateTimelineItems implements [projections.TimelineProjectionStore].
func (s *TimelinesProjectionStore) UpdateTimelineItems(ctx context.Context, id string, f func([]*views.TimelineItem)) error {
	const op = "adapters.postgres.timelines.TimelinesProjectionStore.UpdateTimelineItems"
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{
		Isolation: sql.LevelReadCommitted,
		ReadOnly:  false,
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx,
		`SELECT id, timeline_id, group_id, class_name, content, started_at, finished_at 
		FROM timelines.items 
		WHERE id = $1
		FOR UPDATE;`,
		id,
	)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()
	var items []*views.TimelineItem
	for rows.Next() {
		var item views.TimelineItem
		if err := rows.Scan(
			&item.ID, &item.TimelineID, &item.GroupID, &item.ClassName, &item.Content, &item.Start, &item.End,
		); err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}
		items = append(items, &item)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	rows.Close()
	f(items)
	for _, item := range items {
		if _, err := tx.ExecContext(ctx,
			`UPDATE timelines.items 
			SET class_name = $1, content = $2, finished_at = $3 
			WHERE id = $4 
			AND timeline_id = $5;`,
			item.ClassName, item.Content, item.End, item.ID, item.TimelineID,
		); err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

// UpdateTimelineWithItems implements [projections.TimelineProjectionStore].
func (s *TimelinesProjectionStore) UpdateTimelineWithItems(ctx context.Context, timelineID string, f func(*views.Timeline, []*views.TimelineItem)) error {
	const op = "adapters.postgres.timelines.TimelinesProjectionStore.UpdateTimelineWithItems"
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{
		Isolation: sql.LevelReadCommitted,
		ReadOnly:  false,
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback()
	var timeline views.Timeline
	if err := tx.QueryRowContext(ctx,
		`SELECT id, started_at, finished_at
		FROM timelines.timelines
		WHERE id = $1 
		FOR UPDATE;`,
		timelineID,
	).Scan(&timeline.ID, &timeline.Start, &timeline.End); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	rows, err := tx.QueryContext(ctx,
		`SELECT id, timeline_id, group_id, class_name, content, started_at, finished_at 
		FROM timelines.items 
		WHERE timeline_id = $1
		AND finished_at = $2
		FOR UPDATE;`,
		timelineID, time.Time{},
	)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()
	var items []*views.TimelineItem
	for rows.Next() {
		var item views.TimelineItem
		if err := rows.Scan(
			&item.ID, &item.TimelineID, &item.GroupID, &item.ClassName, &item.Content, &item.Start, &item.End,
		); err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}
		items = append(items, &item)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	rows.Close()
	f(&timeline, items)
	if _, err := tx.ExecContext(ctx,
		`UPDATE timelines.timelines 
		SET finished_at = $1 
		WHERE id = $2;`,
		timeline.End, timeline.ID,
	); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	for _, item := range items {
		if _, err := tx.ExecContext(ctx,
			`UPDATE timelines.items 
			SET class_name = $1, content = $2, finished_at = $3 
			WHERE id = $4 
			AND timeline_id = $5;`,
			item.ClassName, item.Content, item.End, item.ID, item.TimelineID,
		); err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

type TimelineStore struct {
	db *sql.DB
}

// Timeline implements [queries.TimelineStore].
func (s *TimelineStore) Timeline(ctx context.Context, timelineID string) (views.Timeline, error) {
	const op = "adapters.postgres.timelines.TimelineStore.Timeline"
	var timeline views.Timeline
	if err := s.db.QueryRowContext(ctx,
		`SELECT id, started_at, finished_at
		FROM timelines.timelines
		WHERE id = $1;`,
		timelineID,
	).Scan(&timeline.ID, &timeline.Start, &timeline.End); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return views.Timeline{}, queries.ErrNotFound
		}
		return views.Timeline{}, fmt.Errorf("%s: %w", op, err)
	}
	return timeline, nil
}

// TimelineGroups implements [queries.TimelineStore].
func (s *TimelineStore) TimelineGroups(ctx context.Context, groupIDs []string) ([]views.TimelineGroup, error) {
	const op = "adapters.postgres.timelines.TimelineStore.TimelineGroups"
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, class_name, content FROM timelines.groups WHERE id = ANY($1);`,
		pq.Array(groupIDs),
	)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()
	groups := make([]views.TimelineGroup, 0)
	for rows.Next() {
		var group views.TimelineGroup
		if err := rows.Scan(&group.ID, &group.ClassName, &group.Content); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		groups = append(groups, group)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return groups, nil
}

// TimelineItems implements [queries.TimelineStore].
func (s *TimelineStore) TimelineItems(ctx context.Context, timelineID string, groupIDs []string) ([]views.TimelineItem, error) {
	const op = "adapters.postgres.timelines.TimelineStore.TimelineItems"
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, timeline_id, group_id, class_name, content, started_at, finished_at 
		FROM timelines.items 
		WHERE timeline_id = $1
		AND group_id = ANY($2);`,
		timelineID,
		pq.Array(groupIDs),
	)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()
	items := make([]views.TimelineItem, 0)
	for rows.Next() {
		var item views.TimelineItem
		if err := rows.Scan(
			&item.ID, &item.TimelineID, &item.GroupID, &item.ClassName, &item.Content, &item.Start, &item.End,
		); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return items, nil
}

func NewTimelineStore(db *sql.DB) *TimelineStore {
	return &TimelineStore{db: db}
}
