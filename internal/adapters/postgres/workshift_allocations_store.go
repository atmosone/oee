package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/atmosone/oee/internal/views/allocations"
)

type WorkshiftAllocationsStore struct {
	db *sql.DB
}

func NewWorkshiftAllocationsStore(db *sql.DB) *WorkshiftAllocationsStore {
	return &WorkshiftAllocationsStore{db: db}
}

// ForActiveIntervals implements [projections.WorkshiftAllocationsStore].
func (s *WorkshiftAllocationsStore) ForActiveIntervals(ctx context.Context, allocate func([]allocations.Interval) []allocations.Allocation) error {
	const op = "adapters.postgres.WorkshiftAllocationsStore.ForActiveIntervals"
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{
		Isolation: sql.LevelReadCommitted,
		ReadOnly:  false,
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx,
		`SELECT id, started_at, finished_at FROM intervals WHERE status = 'active';`,
	)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()
	intervals := make([]allocations.Interval, 0)
	for rows.Next() {
		var interval allocations.Interval
		if err := rows.Scan(&interval.ID, &interval.StartedAt, &interval.FinishedAt); err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}
		intervals = append(intervals, interval)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	rows.Close()
	for _, allocation := range allocate(intervals) {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO workshift_allocations (workshift_id, interval_id, allocation) 
			VALUES ($1, $2, $3)
			ON CONFLICT (workshift_id, interval_id) DO UPDATE SET allocation = EXCLUDED.allocation;`,
			allocation.WorkshiftID, allocation.IntervalID, allocation.Allocation,
		); err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

// ForActiveWorkshift implements [projections.WorkshiftAllocationsStore].
func (s *WorkshiftAllocationsStore) ForActiveWorkshift(ctx context.Context, allocate func(allocations.Workshift) allocations.Allocation) error {
	const op = "adapters.postgres.WorkshiftAllocationsStore.ForActiveWorkshift"
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{
		Isolation: sql.LevelReadCommitted,
		ReadOnly:  false,
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback()
	var workshift allocations.Workshift
	if err := tx.QueryRowContext(ctx,
		`SELECT id, started_at, finished_at FROM workshifts WHERE status = 'active';`,
	).Scan(&workshift.ID, &workshift.StartedAt, &workshift.FinishedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		return fmt.Errorf("%s: %w", op, err)
	}
	allocation := allocate(workshift)
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO workshift_allocations (workshift_id, interval_id, allocation) 
			VALUES ($1, $2, $3)
			ON CONFLICT (workshift_id, interval_id) DO UPDATE SET allocation = EXCLUDED.allocation;`,
		allocation.WorkshiftID, allocation.IntervalID, allocation.Allocation,
	); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

// ForIntervalWorkshifts implements [projections.WorkshiftAllocationsStore].
func (s *WorkshiftAllocationsStore) ForIntervalWorkshifts(ctx context.Context, intervalID string, allocate func([]allocations.Workshift) []allocations.Allocation) error {
	const op = "adapters.postgres.WorkshiftAllocationsStore.ForIntervalWorkshifts"
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{
		Isolation: sql.LevelReadCommitted,
		ReadOnly:  false,
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx,
		`SELECT wa.workshift_id, w.started_at, w.finished_at 
		FROM workshift_allocations wa 
		JOIN workshifts w ON wa.workshift_id = w.id
		WHERE wa.interval_id = $1;`,
		intervalID,
	)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()
	workshifts := make([]allocations.Workshift, 0)
	for rows.Next() {
		var workshift allocations.Workshift
		if err := rows.Scan(&workshift.ID, &workshift.StartedAt, &workshift.FinishedAt); err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}
		workshifts = append(workshifts, workshift)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	rows.Close()
	for _, allocation := range allocate(workshifts) {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO workshift_allocations (workshift_id, interval_id, allocation) 
			VALUES ($1, $2, $3)
			ON CONFLICT (workshift_id, interval_id) DO UPDATE SET allocation = EXCLUDED.allocation;`,
			allocation.WorkshiftID, allocation.IntervalID, allocation.Allocation,
		); err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

// ForWorkshiftIntervals implements [projections.WorkshiftAllocationsStore].
func (s *WorkshiftAllocationsStore) ForWorkshiftIntervals(ctx context.Context, workshiftID string, allocate func([]allocations.Interval) []allocations.Allocation) error {
	const op = "adapters.postgres.WorkshiftAllocationsStore.ForWorkshiftIntervals"
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{
		Isolation: sql.LevelReadCommitted,
		ReadOnly:  false,
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx,
		`SELECT wa.interval_id, i.started_at, i.finished_at 
		FROM workshift_allocations wa
		JOIN intervals i ON wa.interval_id = i.id
		WHERE wa.workshift_id = $1 AND wa.allocation = 0;`,
		workshiftID,
	)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()
	intervals := make([]allocations.Interval, 0)
	for rows.Next() {
		var interval allocations.Interval
		if err := rows.Scan(&interval.ID, &interval.StartedAt, &interval.FinishedAt); err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}
		intervals = append(intervals, interval)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	rows.Close()
	for _, allocation := range allocate(intervals) {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO workshift_allocations (workshift_id, interval_id, allocation) 
			VALUES ($1, $2, $3)
			ON CONFLICT (workshift_id, interval_id) DO UPDATE SET allocation = EXCLUDED.allocation;`,
			allocation.WorkshiftID, allocation.IntervalID, allocation.Allocation,
		); err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}
