package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/atmosone/cqrs"
	"github.com/atmosone/oee/internal/domain/intervals"
	"github.com/atmosone/oee/internal/domain/workshifts"
	"github.com/atmosone/oee/internal/queries"
	"github.com/atmosone/oee/internal/views"
	"github.com/atmosone/oee/internal/views/timelines"
	"github.com/atmosone/oee/pkg/openapi"
)

func LinesList(db *sql.DB) cqrs.QueryHandlerFunc {
	return func(ctx context.Context, q cqrs.Query) (cqrs.Result, error) {
		const op = "adapters.postgres.queries.LinesList"
		res := make(openapi.LinesList, 0)
		rows, err := db.QueryContext(ctx,
			`SELECT id, name FROM lines;`,
		)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		defer rows.Close()
		for rows.Next() {
			var item openapi.LinesListItem
			if err := rows.Scan(&item.Id, &item.Name); err != nil {
				return nil, fmt.Errorf("%s: %w", op, err)
			}
			res = append(res, item)
		}
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		return res, nil
	}
}

func LineTopology(db *sql.DB) cqrs.QueryHandlerFunc {
	return func(ctx context.Context, q cqrs.Query) (cqrs.Result, error) {
		const op = "adapters.postgres.queries.LineTopology"
		query := q.(queries.LineTopologyQuery)
		res := make(openapi.LineTopology, 0)
		rows, err := db.QueryContext(ctx,
			`SELECT e.id, e.name, e.category FROM equipment e 
			JOIN lines_equipment le ON e.id = le.equipment_id
			WHERE le.line_id = $1
			ORDER BY le.position ASC;`,
			query.Id,
		)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		defer rows.Close()
		for rows.Next() {
			var item openapi.LineTopologyItem
			if err := rows.Scan(&item.Id, &item.Name, &item.Category); err != nil {
				return nil, fmt.Errorf("%s: %w", op, err)
			}
			res = append(res, item)
		}
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		return res, nil
	}
}

func CurrentWorkshift(db *sql.DB) cqrs.QueryHandlerFunc {
	return func(ctx context.Context, q cqrs.Query) (cqrs.Result, error) {
		const op = "adapters.postgres.queries.CurrentWorkshift"
		var res openapi.CurrentWorkshift
		if err := db.QueryRowContext(ctx,
			`SELECT id, name, started_at FROM workshifts WHERE status = $1;`,
			workshifts.StatusActive,
		).Scan(&res.Id, &res.Name, &res.StartedAt); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil, queries.ErrNotFound
			}
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		return res, nil
	}
}

func CurrentInterval(db *sql.DB) cqrs.QueryHandlerFunc {
	return func(ctx context.Context, q cqrs.Query) (cqrs.Result, error) {
		const op = "adapters.postgres.queries.CurrentInterval"
		query := q.(queries.CurrentIntervalQuery)
		var res openapi.CurrentInterval
		if err := db.QueryRowContext(ctx,
			`SELECT id, equipment_id, category, started_at 
			FROM intervals 
			WHERE equipment_id = $1 AND status = $2;`,
			query.EquipmentId, intervals.StatusActive,
		).Scan(
			&res.Id, &res.EquipmentId, &res.Category, &res.StartedAt,
		); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil, queries.ErrNotFound
			}
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		return res, nil
	}
}

func CurrentIntervalsList(db *sql.DB) cqrs.QueryHandlerFunc {
	return func(ctx context.Context, q cqrs.Query) (cqrs.Result, error) {
		const op = "adapters.postgres.queries.CurrentIntervalsList"
		res := make(openapi.CurrentIntervalsList, 0)
		rows, err := db.QueryContext(ctx,
			`SELECT id, equipment_id, category, started_at FROM intervals WHERE status = $1;`,
			intervals.StatusActive,
		)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		defer rows.Close()
		for rows.Next() {
			var item openapi.CurrentInterval
			if err := rows.Scan(
				&item.Id, &item.EquipmentId, &item.Category, &item.StartedAt,
			); err != nil {
				return nil, fmt.Errorf("%s: %w", op, err)
			}
			res = append(res, item)
		}
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		return res, nil
	}
}

func UnqualifiedDowntimes(db *sql.DB) cqrs.QueryHandlerFunc {
	return func(ctx context.Context, q cqrs.Query) (cqrs.Result, error) {
		const op = "adapters.postgres.queries.UnqualifiedDowntimes"
		query := q.(queries.UnqualifiedDowntimesQuery)
		res := make([]views.UnqualifiedDowntime, 0)
		rows, err := db.QueryContext(ctx,
			`SELECT i.id, i.started_at, i.finished_at, i.duration FROM intervals i
		JOIN unqualified_downtimes ud ON i.id = ud.downtime_id
		JOIN workshifts_intervals wi ON i.id = wi.interval_id
		WHERE wi.workshift_id = $1 AND ud.equipment_id = $2 
		ORDER BY i.finished_at ASC;`,
			query.WorkshiftID, query.EquipmentID,
		)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		defer rows.Close()
		for rows.Next() {
			var item views.UnqualifiedDowntime
			if err := rows.Scan(&item.ID, &item.StartedAt, &item.FinishedAt, &item.Duration); err != nil {
				return nil, fmt.Errorf("%s: %w", op, err)
			}
			res = append(res, item)
		}
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		return res, nil
	}
}

func EquipmentSpecifications(db *sql.DB) cqrs.QueryHandlerFunc {
	return func(ctx context.Context, q cqrs.Query) (cqrs.Result, error) {
		const op = "adapters.postgres.queries.EquipmentSpecifications"
		query := q.(queries.EquipmentSpecificationsQuery)
		res := make([]openapi.EquipmentSpecification, 0)
		rows, err := db.QueryContext(ctx,
			`SELECT s.id, s.description FROM specifications s
		JOIN qualification_rules qr ON s.id = qr.specification_id
		WHERE qr.equipment_id = $1 AND s.deprecated = false 
		ORDER BY s.description ASC;`,
			query.EquipmentID,
		)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		defer rows.Close()
		for rows.Next() {
			var item openapi.EquipmentSpecification
			if err := rows.Scan(&item.Id, &item.Description); err != nil {
				return nil, fmt.Errorf("%s: %w", op, err)
			}
			res = append(res, item)
		}
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		return res, nil
	}
}

func WorkshiftsList(db *sql.DB) cqrs.QueryHandlerFunc {
	return func(ctx context.Context, q cqrs.Query) (cqrs.Result, error) {
		const op = "adapters.postgres.queries.WorkshiftsList"
		query := q.(queries.WorkshiftsListQuery)
		res := make(openapi.WorkshiftsList, 0)
		rows, err := db.QueryContext(ctx,
			`SELECT id, name, started_at, finished_at FROM workshifts
			WHERE started_at >= $1 AND started_at < $2
			ORDER BY started_at ASC;`,
			query.Start, query.End,
		)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		defer rows.Close()
		for rows.Next() {
			var item openapi.WorkshiftsListItem
			if err := rows.Scan(&item.Id, &item.Name, &item.StartedAt, &item.FinishedAt); err != nil {
				return nil, fmt.Errorf("%s: %w", op, err)
			}
			res = append(res, item)
		}
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		return res, nil
	}
}

func LineMetrics(db *sql.DB) cqrs.QueryHandlerFunc {
	return func(ctx context.Context, q cqrs.Query) (cqrs.Result, error) {
		const op = "adapters.postgres.queries.LineMetrics"
		query := q.(queries.LineMetricsQuery)
		res := make(openapi.LineMetrics, 0)
		rows, err := db.QueryContext(ctx,
			`SELECT e.id, e.name, e.category, m.availability, m.performance, m.quality, m.oee 
			FROM equipment e
			JOIN oee_metrics m ON e.id = m.equipment_id
			JOIN lines_equipment le ON e.id = le.equipment_id
			WHERE m.workshift_id = $1 
			AND le.line_id = $2
			ORDER BY le.position ASC;`,
			query.WorkshiftID, query.LineID,
		)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		defer rows.Close()
		for rows.Next() {
			var item openapi.EquipmentMetrics
			if err := rows.Scan(
				&item.Id,
				&item.Name,
				&item.Category,
				&item.Availability,
				&item.Performance,
				&item.Quality,
				&item.Oee,
			); err != nil {
				return nil, fmt.Errorf("%s: %w", op, err)
			}
			res = append(res, item)
		}
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		return res, nil
	}
}

func WorkshiftTimeline(db *sql.DB) cqrs.QueryHandlerFunc {
	return func(ctx context.Context, q cqrs.Query) (cqrs.Result, error) {
		const op = ""
		query := q.(queries.WorkshiftTimelineQuery)
		workshift := timelines.Workshift{}
		equipment := make([]timelines.Equipment, 0)
		intervals := make([]timelines.Interval, 0)
		if err := db.QueryRowContext(ctx,
			`SELECT id, started_at, finished_at FROM workshifts WHERE id = $1;`,
			query.WorkshiftID,
		).Scan(&workshift.ID, &workshift.StartedAt, &workshift.FinishedAt); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil, queries.ErrNotFound
			}
			return nil, fmt.Errorf("%s: %w", op, err)
		}

		equipmentRows, err := db.QueryContext(ctx,
			`SELECT e.id, e.name FROM equipment e 
			JOIN lines_equipment le ON e.id = le.equipment_id 
			WHERE le.line_id = $1
			ORDER BY le.position ASC;`,
			query.LineID,
		)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		defer equipmentRows.Close()
		for equipmentRows.Next() {
			var e timelines.Equipment
			if err := equipmentRows.Scan(&e.ID, &e.Name); err != nil {
				return nil, fmt.Errorf("%s: %w", op, err)
			}
			equipment = append(equipment, e)
		}
		if err := equipmentRows.Err(); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		equipmentRows.Close()

		intervalsRows, err := db.QueryContext(ctx,
			`SELECT wa.interval_id, i.equipment_id, i.category, i.started_at, i.finished_at
				FROM workshift_allocations wa
				JOIN intervals i ON wa.interval_id = i.id
				JOIN lines_equipment le ON i.equipment_id = le.equipment_id
				WHERE wa.workshift_id = $1
				AND le.line_id = $2
				ORDER BY i.started_at ASC;`,
			query.WorkshiftID,
			query.LineID,
		)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		defer intervalsRows.Close()
		for intervalsRows.Next() {
			var i timelines.Interval
			if err := intervalsRows.Scan(&i.ID, &i.EquipmentID, &i.Category, &i.StartedAt, &i.FinishedAt); err != nil {
				return nil, fmt.Errorf("%s: %w", op, err)
			}
			intervals = append(intervals, i)
		}
		if err := intervalsRows.Err(); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		intervalsRows.Close()
		return timelines.Timeline{
			Workshift: workshift,
			Equipment: equipment,
			Intervals: intervals,
		}, nil
	}
}
