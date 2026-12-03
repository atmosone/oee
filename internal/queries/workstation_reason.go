package queries

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/atmosone/cqrs"
	"github.com/atmosone/oee/internal/core/qualification"
	"github.com/atmosone/oee/internal/core/specifications"
	"github.com/atmosone/oee/pkg/openapi/workstation"
)

type WorkstationReason struct {
	ID          string `json:"id"`
	Description string `json:"description"`
}

func addWorkstationReason(db *sql.DB, logger *slog.Logger) cqrs.EventHandlerFunc {
	return func(ctx context.Context, e cqrs.Event) {
		const op = "modules.workstations.addWorkstationReason"
		event := e.(qualification.RuleCreatedEvent)
		if _, err := db.ExecContext(ctx,
			`INSERT INTO workstations.reasons (workstation_id, id, description)
			VALUES ($1, $2, $3);`,
			event.EquipmentID, event.SpecificationID, event.SpecificationDescription,
		); err != nil {
			logger.ErrorContext(ctx, `failed to add reason`,
				slog.String("op", op), slog.Any("error", err))
		}
	}
}

func deleteWorkstationReason(db *sql.DB, logger *slog.Logger) cqrs.EventHandlerFunc {
	return func(ctx context.Context, e cqrs.Event) {
		const op = "modules.workstations.deleteWorkstationReason"
		var err error
		switch event := e.(type) {
		case qualification.RuleRemovedEvent:
			_, err = db.ExecContext(ctx,
				`DELETE FROM workstations.reasons WHERE workstaion_id = $1 AND id = $2;`,
				event.EquipmentID, event.SpecificationID,
			)
		case specifications.DeprecatedEvent:
			_, err = db.ExecContext(ctx,
				`DELETE FROM workstations.reasons WHERE id = $1;`,
				event.ID,
			)
		default:
			return
		}
		if err != nil {
			logger.ErrorContext(ctx, `failed to delete workstation downtime reason`,
				slog.String("op", op), slog.Any("error", err))
		}
	}
}

const queryTypeWorkstationReasons = cqrs.QueryType("workstation_reasons")

type workstationReasonsQuery struct{ workstationID string }

func (q workstationReasonsQuery) Type() cqrs.QueryType {
	return queryTypeWorkstationReasons
}
func NewWorkstationReasonsQuery(workstationID string) (cqrs.Query, error) {
	return workstationReasonsQuery{workstationID}, nil
}

func workstationReasonsQueryHandlerFunc(db *sql.DB) cqrs.QueryHandlerFunc {
	return func(ctx context.Context, q cqrs.Query) (cqrs.Result, error) {
		const op = "modules.workstation.workstationReasonsQueryHandlerFunc"
		query := q.(workstationReasonsQuery)
		rows, err := db.QueryContext(ctx,
			`SELECT id, description FROM workstations.reasons WHERE workstation_id = $1;`,
			query.workstationID,
		)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		defer rows.Close()
		reasons := make([]WorkstationReason, 0)
		for rows.Next() {
			var reason WorkstationReason
			if err := rows.Scan(&reason.ID, &reason.Description); err != nil {
				return nil, fmt.Errorf("%s: %w", op, err)
			}
			reasons = append(reasons, reason)
		}
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		return reasons, nil
	}
}

type WorkstationReasonsReader struct {
	logger *slog.Logger
	app    cqrs.QueryHandler
}

// WorkstationReasons implements [workstation.ServerInterface].
func (wrr *WorkstationReasonsReader) WorkstationReasons(
	w http.ResponseWriter, r *http.Request,
	params workstation.WorkstationReasonsParams) {
	const op = "modules.workstations.reasons.ReasonsReader.WorkstationReasons"
	log := wrr.logger.With(slog.String("op", op))
	ctx := r.Context()
	query, err := NewWorkstationReasonsQuery(params.Id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	res, err := wrr.app.HandleQuery(ctx, query)
	if err != nil {
		log.ErrorContext(ctx, "failed to read reasons", slog.Any("error", err))
		w.WriteHeader(http.StatusInternalServerError)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(res)
}

func UseWorkstationReasonsReader(app cqrs.App, db *sql.DB, logger *slog.Logger) *WorkstationReasonsReader {
	app.OnEvent(qualification.EventTypeRuleCreated, addWorkstationReason(db, logger))
	app.OnEvent(qualification.EventTypeRuleRemoved, deleteWorkstationReason(db, logger))
	app.OnEvent(specifications.EventTypeDeprecated, deleteWorkstationReason(db, logger))
	app.OnQuery(queryTypeWorkstationReasons, workstationReasonsQueryHandlerFunc(db))
	return &WorkstationReasonsReader{logger, app}
}
