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
	"time"

	"github.com/atmosone/cqrs"
	"github.com/atmosone/oee/internal/core/equipment"
	"github.com/atmosone/oee/internal/core/intervals"
	"github.com/atmosone/oee/pkg/openapi/workstation"
)

var ErrWorkstationStateNotFound = errors.New("workstations: state not found")

type WorkstationStateValue string

const (
	WorkstationStateValueDowntime  = WorkstationStateValue("downtime")
	WorkstationStateValueWorktime  = WorkstationStateValue("worktime")
	WorkstationStateValueUndefined = WorkstationStateValue("undefined")
)

type WorkstationState struct {
	Value     WorkstationStateValue `json:"value"`
	UpdatedAt time.Time             `json:"updated_at"`
}

func setWorkstationState(db *sql.DB, logger *slog.Logger) cqrs.EventHandlerFunc {
	return func(ctx context.Context, e cqrs.Event) {
		const op = "modules.workstations.setWorkstationState"
		const query = `UPDATE workstations.states SET value = $1, updated_at = $2 WHERE id = $3;`
		var value WorkstationStateValue
		var updatedAt time.Time
		switch event := e.(type) {
		case equipment.CreatedEvent:
			value = WorkstationStateValueUndefined
			updatedAt = time.Now().UTC()
		case intervals.StartedEvent:
			switch event.Category {
			case string(intervals.CategoryDowntime):
				value = WorkstationStateValueDowntime
			case string(intervals.CategoryWorktime):
				value = WorkstationStateValueWorktime
			default:
				value = WorkstationStateValueUndefined
			}
			updatedAt = event.StartedAt
		default:
			return
		}
		if _, err := db.ExecContext(ctx, query, value, updatedAt); err != nil {
			logger.ErrorContext(ctx, "failed to set workstation state",
				slog.String("op", op), slog.Any("error", err))
		}
	}
}

const queryTypeWorkstationState = cqrs.QueryType("workstation_state")

type workstationStateQuery struct{ workstationID string }

func (q workstationStateQuery) Type() cqrs.QueryType { return queryTypeWorkstationState }
func NewStateQuery(workstationID string) (cqrs.Query, error) {
	return workstationStateQuery{workstationID}, nil
}

func workstationStateQueryHandlerFunc(db *sql.DB) cqrs.QueryHandlerFunc {
	return func(ctx context.Context, q cqrs.Query) (cqrs.Result, error) {
		const op = "modules.workstations.stateQueryHandlerFunc"
		query := q.(workstationStateQuery)
		var state WorkstationState
		if err := db.QueryRowContext(ctx,
			`SELECT value, updated_at FROM workstations.states WHERE id = $1;`,
			query.workstationID,
		).Scan(&state.Value, &state.UpdatedAt); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil, ErrWorkstationStateNotFound
			}
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		return state, nil
	}
}

type WorkstationStateReader struct {
	logger *slog.Logger
	app    cqrs.QueryHandler
}

// WorkstationState implements [workstation.ServerInterface].
func (sr *WorkstationStateReader) WorkstationState(
	w http.ResponseWriter, r *http.Request,
	params workstation.WorkstationStateParams) {
	const op = "modules.workstations.states.WorkstationStateReader.WorkstationState"
	log := sr.logger.With(slog.String("op", op))
	ctx := r.Context()
	query, err := NewStateQuery(params.Id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	res, err := sr.app.HandleQuery(ctx, query)
	if err != nil {
		if errors.Is(err, ErrWorkstationStateNotFound) {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		log.ErrorContext(ctx, "failed to read state", slog.Any("error", err))
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(res)
}

func UseWorkstationStateReader(app cqrs.App, db *sql.DB, logger *slog.Logger) *WorkstationStateReader {
	app.OnEvent(equipment.EventTypeCreated, setWorkstationState(db, logger))
	app.OnEvent(intervals.EventTypeStarted, setWorkstationState(db, logger))
	app.OnQuery(queryTypeWorkstationState, workstationStateQueryHandlerFunc(db))
	return &WorkstationStateReader{logger, app}
}
