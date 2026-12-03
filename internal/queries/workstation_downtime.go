package queries

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/atmosone/cqrs"
	"github.com/atmosone/oee/internal/core/intervals"
	"github.com/atmosone/oee/internal/core/qualification"
	"github.com/atmosone/oee/internal/core/workshifts"
	"github.com/atmosone/oee/pkg/openapi/workstation"
)

const DefaultWorkstationDowntimeThreshold = 5 * time.Minute

type WorkstationDowntime struct {
	ID         string        `json:"id"`
	StartedAt  time.Time     `json:"started_at"`
	FinishedAt time.Time     `json:"finished_at"`
	Duration   time.Duration `json:"duration"`
}

func addWorkstationDowntime(db *sql.DB, logger *slog.Logger, threshold time.Duration) cqrs.EventHandlerFunc {
	return func(ctx context.Context, e cqrs.Event) {
		const op = "app.queries.workstation_downtime.addWorkstationDowntime"
		const query = `INSERT INTO workstations.downtimes (id, workstation_id, started_at, finished_at, duration)
		VALUES ($1, $2, $3, $4, $5);`
		event := e.(intervals.FinishedEvent)
		if event.Category != string(intervals.CategoryDowntime) ||
			event.Duration < threshold {
			return
		}
		if _, err := db.ExecContext(ctx,
			query,
			event.ID,
			event.EquipmentID,
			event.FinishedAt.Add(-1*event.Duration), event.FinishedAt,
			event.Duration,
		); err != nil {
			logger.ErrorContext(ctx, "failed to add downtime",
				slog.String("op", op), slog.Any("error", err))
			return
		}
	}
}

func deleteWorkstationDowntime(db *sql.DB, logger *slog.Logger) cqrs.EventHandlerFunc {
	return func(ctx context.Context, e cqrs.Event) {
		const op = "app.queries.workstation_downtime.deleteWorkstationDowntime"
		const query = `DELETE FROM workstations.downtimes WHERE id = $1;`
		event := e.(qualification.DowntimeQualifiedEvent)
		if _, err := db.ExecContext(ctx, query, event.DowntimeID); err != nil {
			logger.ErrorContext(ctx, "failed to delete downtime",
				slog.String("op", op), slog.Any("error", err))
			return
		}
	}
}

func clearWorkstationDowntimes(db *sql.DB, logger *slog.Logger) cqrs.EventHandlerFunc {
	return func(ctx context.Context, e cqrs.Event) {
		const op = "app.queries.workstation_downtime.clearWorkstationDowntimes"
		const query = `DELETE FROM workstations.downtimes;`
		if _, err := db.ExecContext(ctx, query); err != nil {
			logger.ErrorContext(ctx, "failed to clear downtimes",
				slog.String("op", op), slog.Any("error", err))
			return
		}
	}
}

const queryTypeWorkstationDowntimes = cqrs.QueryType("workstation_downtimes")

type workstationDowntimesQuery struct {
	workstationID string
}

func (q workstationDowntimesQuery) Type() cqrs.QueryType {
	return queryTypeWorkstationDowntimes
}

func NewWorkstationDowntimesQuery(workstationID string) (cqrs.Query, error) {
	return workstationDowntimesQuery{workstationID}, nil
}

func workstationDowntimesQueryHandlerFunc(db *sql.DB) cqrs.QueryHandlerFunc {
	return func(ctx context.Context, q cqrs.Query) (cqrs.Result, error) {
		const op = "app.queries.workstation_downtime.workstationDowntimesQueryHandlerFunc"
		query := q.(workstationDowntimesQuery)
		rows, err := db.QueryContext(ctx,
			`SELECT id, started_at, finished_at, duration
			FROM workstations.downtimes
			WHERE workstation_id = $1;`,
			query.workstationID,
		)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		defer rows.Close()
		downtimes := make([]WorkstationDowntime, 0)
		for rows.Next() {
			var downtime WorkstationDowntime
			if err := rows.Scan(
				&downtime.ID, &downtime.StartedAt,
				&downtime.FinishedAt, &downtime.Duration,
			); err != nil {
				return nil, fmt.Errorf("%s: %w", op, err)
			}
			downtimes = append(downtimes, downtime)
		}
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		return downtimes, nil
	}
}

type WorkstationDowntimesReader struct {
	logger  *slog.Logger
	handler cqrs.QueryHandler
}

// WorkstationDowntimes implements [workstation.ServerInterface].
func (wdr *WorkstationDowntimesReader) WorkstationDowntimes(
	w http.ResponseWriter, r *http.Request,
	params workstation.WorkstationDowntimesParams) {
	const op = "modules.workstations.DowntimesReader.WorkstationDowntimes"
	log := wdr.logger.With(slog.String("op", op))
	ctx := r.Context()
	query, err := NewWorkstationDowntimesQuery(params.Id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	res, err := wdr.handler.HandleQuery(ctx, query)
	if err != nil {
		log.ErrorContext(ctx, "failed to read downtimes", slog.Any("error", err))
		w.WriteHeader(http.StatusInternalServerError)
	}
	data := make([]workstation.Downtime, 0)
	for _, downtime := range res.([]WorkstationDowntime) {
		data = append(data, workstation.Downtime{
			Id:         downtime.ID,
			StartedAt:  downtime.StartedAt,
			FinishedAt: downtime.FinishedAt,
			Duration:   downtime.Duration.Truncate(time.Second).String(),
		})
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(data)
}

func UseWorkstationDowntimesReader(app cqrs.App, db *sql.DB, logger *slog.Logger, threshold time.Duration) *WorkstationDowntimesReader {
	if threshold == 0 {
		threshold = DefaultWorkstationDowntimeThreshold
	}
	app.OnEvent(intervals.EventTypeFinished, addWorkstationDowntime(db, logger, threshold))
	app.OnEvent(qualification.EventTypeDowntimeQualified, deleteWorkstationDowntime(db, logger))
	app.OnEvent(workshifts.EventTypeStarted, clearWorkstationDowntimes(db, logger))
	app.OnQuery(queryTypeWorkstationDowntimes, workstationDowntimesQueryHandlerFunc(db))
	return &WorkstationDowntimesReader{logger, app}
}
