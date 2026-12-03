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
	"github.com/atmosone/oee/internal/core/workshifts"
)

var ErrWorkstationSessionNotFound = errors.New("workstations: session not found")

type WorkstationSession struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	StartedAt time.Time `json:"started_at"`
}

func setWorkstationSession(db *sql.DB, logger *slog.Logger) cqrs.EventHandlerFunc {
	return func(ctx context.Context, e cqrs.Event) {
		const op = "modules.workstations.setWorkstationSession"
		const query = `INSERT INTO workstations.session (id, name, started_at) VALUES ($1, $2, $3);`
		event := e.(workshifts.StartedEvent)
		if _, err := db.ExecContext(ctx, query, event.ID, event.Name, event.StartedAt); err != nil {
			logger.ErrorContext(ctx, "failed to set workstations session",
				slog.String("op", op), slog.Any("error", err))
		}
	}
}

func resetWorkstationSession(db *sql.DB, logger *slog.Logger) cqrs.EventHandlerFunc {
	return func(ctx context.Context, e cqrs.Event) {
		const op = "modules.workstations.resetWorkstationSession"
		const query = `DELETE FROM workstations.session;`
		if _, err := db.ExecContext(ctx, query); err != nil {
			logger.ErrorContext(ctx, "failed to reset workstations session",
				slog.String("op", op), slog.Any("error", err))
		}
	}
}

const queryTypeWorkstationSession = cqrs.QueryType("workstation_session")

type workstationSessionQuery struct{}

func (q workstationSessionQuery) Type() cqrs.QueryType { return queryTypeWorkstationSession }
func NewWorkstationSessionQuery() (cqrs.Query, error)  { return workstationSessionQuery{}, nil }

func sessionQueryHandlerFunc(db *sql.DB) cqrs.QueryHandlerFunc {
	return func(ctx context.Context, q cqrs.Query) (cqrs.Result, error) {
		const op = "modules.workstations.sessionQueryHandlerFunc"
		var session WorkstationSession
		if err := db.QueryRowContext(ctx,
			`SELECT id, name, started_at FROM workstations.session LIMIT 1;`,
		).Scan(&session.ID, &session.Name, &session.StartedAt); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil, ErrWorkstationSessionNotFound
			}
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		return session, nil
	}
}

type WorkstationSessionReader struct {
	logger *slog.Logger
	app    cqrs.QueryHandler
}

// WorkstationSession implements [workstation.ServerInterface].
func (wsr *WorkstationSessionReader) WorkstationSession(w http.ResponseWriter, r *http.Request) {
	const op = "modules.workstations.session.SessionReader.WorkstationSession"
	log := wsr.logger.With(slog.String("op", op))
	ctx := r.Context()
	query, _ := NewWorkstationSessionQuery()
	res, err := wsr.app.HandleQuery(ctx, query)
	if err != nil {
		if errors.Is(err, ErrWorkstationSessionNotFound) {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		log.ErrorContext(ctx, "failed to read session")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(res)
}

func UseWorkstationSessionReader(app cqrs.App, db *sql.DB, logger *slog.Logger) *WorkstationSessionReader {
	app.OnEvent(workshifts.EventTypeStarted, setWorkstationSession(db, logger))
	app.OnEvent(workshifts.EventTypeFinished, resetWorkstationSession(db, logger))
	app.OnQuery(queryTypeWorkstationSession, sessionQueryHandlerFunc(db))
	return &WorkstationSessionReader{logger, app}
}
