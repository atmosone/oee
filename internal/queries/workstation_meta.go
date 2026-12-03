package queries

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
	"github.com/atmosone/oee/internal/core/equipment"
	"github.com/atmosone/oee/internal/core/lines"
	"github.com/atmosone/oee/pkg/openapi/workstation"
)

var ErrWorkstationMetaNotFound = errors.New("workstations: meta not found")

type WorkstationMeta struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Line string `json:"line"`
}

func addWorkstationMeta(db *sql.DB, logger *slog.Logger) cqrs.EventHandlerFunc {
	return func(ctx context.Context, e cqrs.Event) {
		const op = "modules.workstations.addMeta"
		const query = `INSERT INTO workstations.workstations (id, name, line) VALUES ($1, $2, $3);`
		event := e.(equipment.CreatedEvent)
		if _, err := db.ExecContext(ctx, query, event.ID, event.Name, ""); err != nil {
			logger.ErrorContext(ctx, "failed to add workstation",
				slog.String("op", op), slog.Any("error", err))
		}
	}
}

func setWorkstationMetaLine(db *sql.DB, logger *slog.Logger) cqrs.EventHandlerFunc {
	return func(ctx context.Context, e cqrs.Event) {
		const op = "modules.workstations.setLine"
		var err error
		switch event := e.(type) {
		case lines.EquipmentAddedEvent:
			_, err = db.ExecContext(ctx,
				`UPDATE workstations.meta SET line = $1 WHERE id = $2;`,
				event.Name, event.EquipmentID)
		case lines.EquipmentRemovedEvent:
			_, err = db.ExecContext(ctx,
				`UPDATE workstations.meta SET line = '' WHERE id = $1;`,
				event.EquipmentID)
		}
		if err != nil {
			logger.ErrorContext(ctx, "failed to set workstation line",
				slog.String("op", op), slog.Any("error", err))
		}
	}
}

const queryTypeWorkstationMeta = cqrs.QueryType("workstation_meta")

type workstationMetaQuery struct{ workstationID string }

func (q workstationMetaQuery) Type() cqrs.QueryType { return queryTypeWorkstationMeta }

func NewWorkstationMetaQuery(workstationID string) (cqrs.Query, error) {
	return workstationMetaQuery{workstationID}, nil
}

func workstationMetaQueryHandlerFunc(db *sql.DB) cqrs.QueryHandlerFunc {
	return func(ctx context.Context, q cqrs.Query) (cqrs.Result, error) {
		const op = "modules.workstations.metaQueryHandlerFunc"
		query := q.(workstationMetaQuery)
		var meta WorkstationMeta
		if err := db.QueryRowContext(ctx,
			`SELECT id, name, line FROM workstations.workstations WHERE id = $1;`,
			query.workstationID,
		).Scan(&meta.ID, &meta.Name, &meta.Line); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil, ErrWorkstationMetaNotFound
			}
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		return meta, nil
	}
}

type WorkstationMetaReader struct {
	logger *slog.Logger
	app    cqrs.QueryHandler
}

// WorkstationMeta implements [workstation.ServerInterface].
func (mr *WorkstationMetaReader) WorkstationMeta(
	w http.ResponseWriter, r *http.Request,
	params workstation.WorkstationMetaParams) {
	const op = "modules.workstations.meta.MetaReader.WorkstationMeta"
	log := mr.logger.With(slog.String("op", op))
	ctx := r.Context()
	query, err := NewWorkstationMetaQuery(params.Id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	res, err := mr.app.HandleQuery(ctx, query)
	if err != nil {
		if errors.Is(err, ErrWorkstationMetaNotFound) {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		log.ErrorContext(ctx, "failed to read meta", slog.Any("error", err))
		w.WriteHeader(http.StatusInternalServerError)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(res)
}

func UseWorkstationMetaReader(app cqrs.App, db *sql.DB, logger *slog.Logger) *WorkstationMetaReader {
	app.OnEvent(equipment.EventTypeCreated, addWorkstationMeta(db, logger))
	app.OnEvent(lines.EventTypeEquipmentAdded, setWorkstationMetaLine(db, logger))
	app.OnEvent(lines.EventTypeEquipmentRemoved, setWorkstationMetaLine(db, logger))
	app.OnQuery(queryTypeWorkstationMeta, workstationMetaQueryHandlerFunc(db))
	return &WorkstationMetaReader{logger, app}
}
