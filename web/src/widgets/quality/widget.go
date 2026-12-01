package quality

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/atmosone/cqrs"
	"github.com/atmosone/oee/internal/domain/production"
	"github.com/atmosone/oee/internal/domain/workshifts"
	"github.com/atmosone/oee/web/src/widgets/quality/openapi"
)

var ErrNotFound = errors.New("")

type StorePort interface {
	QualityMetrics(ctx context.Context, params openapi.QualityMetricsParams) (openapi.QualityMetrics, error)
	ForEachEquipment(ctx context.Context, create func(equipmentID string) openapi.QualityMetrics) error
	ForEachWorkshiftMetrics(ctx context.Context, workshiftID string, update func(*openapi.QualityMetrics)) error
	ForOpenedEquipmentMetrics(ctx context.Context, equipmentID string, update func(*openapi.QualityMetrics)) error
}

type Widget struct {
	store  StorePort
	logger *slog.Logger
}

func New(logger *slog.Logger, store StorePort) *Widget {
	return &Widget{store: store, logger: logger}
}

func (w *Widget) HandleEvent(ctx context.Context, e cqrs.Event) {
	switch event := e.(type) {
	case workshifts.StartedEvent:
		w.onWorkshiftStarted(ctx, event)
	case workshifts.FinishedEvent:
		w.onWorkshiftFinished(ctx, event)
	case production.IncreasedEvent:
		w.onProductionIncreased(ctx, event)
	}
}

func (w *Widget) Types() []cqrs.EventType {
	return []cqrs.EventType{
		workshifts.EventTypeStarted,
		workshifts.EventTypeFinished,
		production.EventTypeIncreased,
	}
}

func (w *Widget) Attach(baseRouter *http.ServeMux, baseURL string) {
	openapi.HandlerWithOptions(w, openapi.StdHTTPServerOptions{
		BaseRouter: baseRouter,
		BaseURL:    baseURL,
	})
}

func (w *Widget) onWorkshiftStarted(ctx context.Context, event workshifts.StartedEvent) {
	const op = "web.src.widgets.quality.widget.onWorkshiftStarted"
	if err := w.store.ForEachEquipment(ctx, func(equipmentID string) openapi.QualityMetrics {
		return openapi.QualityMetrics{
			WorkshiftId: event.ID,
			EquipmentId: equipmentID,
			Status:      openapi.Opened,
			Good:        0,
			Defect:      0,
			Total:       0,
			Quality:     1,
			CreatedAt:   event.StartedAt,
			UpdatedAt:   event.StartedAt,
		}
	}); err != nil {
		w.logger.ErrorContext(ctx, `failed to open quality metrics`,
			slog.String("op", op),
			slog.String("event_type", event.Type().String()),
			slog.String("workshift_id", event.ID),
			slog.Any("error", err),
		)
		return
	}
	w.logger.DebugContext(ctx, `quality metrics opened`,
		slog.String("op", op),
		slog.String("event_type", event.Type().String()),
		slog.String("workshift_id", event.ID),
	)
}

func (w *Widget) onWorkshiftFinished(ctx context.Context, event workshifts.FinishedEvent) {
	const op = "web.src.widgets.quality.widget.onWorkshiftFinished"
	if err := w.store.ForEachWorkshiftMetrics(ctx, event.ID, func(m *openapi.QualityMetrics) {
		m.Status = openapi.Closed
		m.UpdatedAt = event.FinishedAt
	}); err != nil {
		w.logger.ErrorContext(ctx, `failed to close quality metrics`,
			slog.String("op", op),
			slog.String("event_type", event.Type().String()),
			slog.String("workshift_id", event.ID),
			slog.Any("error", err),
		)
		return
	}
	w.logger.DebugContext(ctx, `quality metrics closed`,
		slog.String("op", op),
		slog.String("event_type", event.Type().String()),
		slog.String("workshift_id", event.ID),
	)
}

func (w *Widget) onProductionIncreased(ctx context.Context, event production.IncreasedEvent) {
	const op = "web.src.widgets.quality.widget.onProductionIncreased"
	if err := w.store.ForOpenedEquipmentMetrics(ctx, event.EquipmentID, func(m *openapi.QualityMetrics) {
		switch event.Category {
		case "good":
			m.Good += int(event.Growth)
		case "defect":
			m.Defect += int(event.Growth)
		}
		m.Total = m.Good + m.Defect
		if m.Total == 0 {
			m.Quality = 1
		} else {
			m.Quality = float32(m.Good) / float32(m.Total)
		}
		m.UpdatedAt = event.IncreasedAt
	}); err != nil {
		w.logger.ErrorContext(ctx, `failed to update quality metrics`,
			slog.String("op", op),
			slog.String("event_type", event.Type().String()),
			slog.String("equipment_id", event.EquipmentID),
			slog.Any("error", err),
		)
		return
	}
	w.logger.DebugContext(ctx, `quality metrics updated`,
		slog.String("op", op),
		slog.String("event_type", event.Type().String()),
		slog.String("equipment_id", event.EquipmentID),
	)
}

func (w *Widget) QualityMetrics(wr http.ResponseWriter, r *http.Request, params openapi.QualityMetricsParams) {
	const op = "web.src.widgets.quality.widget.QualityMetrics"
	ctx := r.Context()
	res, err := w.store.QualityMetrics(ctx, params)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			http.Error(wr, err.Error(), http.StatusNotFound)
			return
		}
		w.logger.ErrorContext(ctx, `failed to read quality metrics`,
			slog.String("op", op),
			slog.Any("error", err),
		)
		wr.WriteHeader(http.StatusInternalServerError)
		return
	}
	wr.Header().Set("Content-Type", "application/json")
	wr.WriteHeader(http.StatusOK)
	json.NewEncoder(wr).Encode(res)
}

//go:embed .schema.sql
var ddl string

func Migrate(db *sql.DB) error {
	const op = "web.src.widgets.quality.widget.Migrate"
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback()
	if _, err := tx.Exec(ddl); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

type Store struct{ db *sql.DB }

func NewStore(db *sql.DB) *Store { return &Store{db: db} }

func (s *Store) ForEachEquipment(ctx context.Context, create func(equipmentID string) openapi.QualityMetrics) error {
	const op = "web.src.widgets.quality.widget.Store.ForEachEquipment"
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{
		Isolation: sql.LevelReadCommitted,
		ReadOnly:  false,
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx, `SELECT id FROM equipment;`)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	rows.Close()
	for _, id := range ids {
		metrics := create(id)
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO quality_metrics (workshift_id, equipment_id, status, good, defect, total, quality, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9);`,
			metrics.WorkshiftId, metrics.EquipmentId, metrics.Status,
			metrics.Good, metrics.Defect, metrics.Total, metrics.Quality,
			metrics.CreatedAt, metrics.UpdatedAt,
		); err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func (s *Store) ForEachWorkshiftMetrics(ctx context.Context, workshiftID string, update func(*openapi.QualityMetrics)) error {
	const op = "web.src.widgets.quality.widget.Store.ForEachWorkshiftMetrics"
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{
		Isolation: sql.LevelReadCommitted,
		ReadOnly:  false,
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx,
		`SELECT workshift_id, equipment_id, status, good, defect, total, quality, created_at, updated_at 
		FROM quality_metrics
		WHERE workshift_id = $1;`,
		workshiftID,
	)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()
	var list []openapi.QualityMetrics
	for rows.Next() {
		var metrics openapi.QualityMetrics
		if err := rows.Scan(
			&metrics.WorkshiftId, &metrics.EquipmentId, &metrics.Status,
			&metrics.Good, &metrics.Defect, &metrics.Total, &metrics.Quality,
			&metrics.CreatedAt, &metrics.UpdatedAt,
		); err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}
		list = append(list, metrics)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	rows.Close()
	for _, metrics := range list {
		update(&metrics)
		if _, err := tx.ExecContext(ctx,
			`UPDATE quality_metrics 
		SET status = $1, good = $2, defect = $3, total = $4, quality = $5, updated_at = $6
		WHERE workshift_id = $7
		AND equipment_id = $8;`,
			metrics.Status,
			metrics.Good, metrics.Defect,
			metrics.Total, metrics.Quality,
			metrics.UpdatedAt,
			metrics.WorkshiftId, metrics.EquipmentId,
		); err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func (s *Store) ForOpenedEquipmentMetrics(ctx context.Context, equipmentID string, update func(*openapi.QualityMetrics)) error {
	const op = "web.src.widgets.quality.widget.Store.ForOpenedEquipmentMetrics"
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{
		Isolation: sql.LevelReadCommitted,
		ReadOnly:  false,
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback()
	var metrics openapi.QualityMetrics
	if err := tx.QueryRowContext(ctx,
		`SELECT workshift_id, equipment_id, status, good, defect, total, quality, created_at, updated_at 
		FROM quality_metrics
		WHERE equipment_id = $1
		AND status = 'opened';`,
		equipmentID,
	).Scan(&metrics.WorkshiftId, &metrics.EquipmentId, &metrics.Status,
		&metrics.Good, &metrics.Defect, &metrics.Total, &metrics.Quality,
		&metrics.CreatedAt, &metrics.UpdatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		return fmt.Errorf("%s: %w", op, err)
	}
	update(&metrics)
	if _, err := tx.ExecContext(ctx,
		`UPDATE quality_metrics 
		SET status = $1, good = $2, defect = $3, total = $4, quality = $5, updated_at = $6
		WHERE workshift_id = $7
		AND equipment_id = $8;`,
		metrics.Status,
		metrics.Good, metrics.Defect,
		metrics.Total, metrics.Quality,
		metrics.UpdatedAt,
		metrics.WorkshiftId, metrics.EquipmentId,
	); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func (s *Store) QualityMetrics(ctx context.Context, params openapi.QualityMetricsParams) (openapi.QualityMetrics, error) {
	const op = "web.src.widgets.quality.widget.Store.QualityMetrics"
	var metrics openapi.QualityMetrics
	if err := s.db.QueryRowContext(ctx,
		`SELECT workshift_id, equipment_id, status, good, defect, total, quality, created_at, updated_at 
		FROM quality_metrics
		WHERE workshift_id = $1
		AND equipment_id = $2;`,
		params.WorkshiftId,
		params.EquipmentId,
	).Scan(&metrics.WorkshiftId, &metrics.EquipmentId, &metrics.Status,
		&metrics.Good, &metrics.Defect, &metrics.Total, &metrics.Quality,
		&metrics.CreatedAt, &metrics.UpdatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return openapi.QualityMetrics{}, ErrNotFound
		}
		return openapi.QualityMetrics{}, fmt.Errorf("%s: %w", op, err)
	}
	return metrics, nil
}
