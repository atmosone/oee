package commands

import (
	"context"
	"database/sql"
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

const commandTypeStartInterval = cqrs.CommandType("start_interval")

type startIntervalCommand struct {
	id          intervals.ID
	equipmentID equipment.ID
	category    intervals.Category
	startedAt   time.Time
}

func (cmd startIntervalCommand) Type() cqrs.CommandType {
	return commandTypeStartInterval
}

func NewStartIntervalCommand(
	id intervals.ID,
	equipmentID equipment.ID,
	category intervals.Category,
	startedAt time.Time,
) (cqrs.Command, error) {
	return startIntervalCommand{id, equipmentID, category, startedAt}, nil
}

func startIntervalCommandHandlerFunc(db *sql.DB) cqrs.CommandHandlerFunc {
	return func(ctx context.Context, c cqrs.Command) ([]cqrs.Event, error) {
		const op = "app.commands.startIntervalCommandHandlerFunc"
		cmd := c.(startIntervalCommand)
		tx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted, ReadOnly: false})
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		defer tx.Rollback()

		equipment := &intervals.Equipment{}
		if err := tx.QueryRowContext(ctx,
			`SELECT id FROM core.equipment WHERE id = $1;`,
			cmd.equipmentID,
		).Scan(&equipment.ID); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil, intervals.ErrEquipmentNotExists
			}
			return nil, fmt.Errorf("%s: %w", op, err)
		}

		var active intervals.Interval
		if err := tx.QueryRowContext(ctx,
			`SELECT id, equipment_id, status, category, started_at, finished_at, duration
			FROM core.intervals
			WHERE equipment_id = $1
			AND status = $2;`,
			equipment.ID, intervals.StatusActive,
		).Scan(&active.ID, &active.EquipmentID,
			&active.Status, &active.Category,
			&active.StartedAt, &active.FinishedAt,
			&active.Duration,
		); err != nil {
			if !errors.Is(err, sql.ErrNoRows) {
				return nil, fmt.Errorf("%s: %w", op, err)
			}
		} else {
			equipment.Active = &active
		}

		if err := equipment.StartInterval(cmd.id, cmd.category, cmd.startedAt); err != nil {
			return nil, err
		}

		for _, event := range equipment.Events {
			switch e := event.(type) {
			case intervals.FinishedEvent:
				if _, err := tx.ExecContext(ctx,
					`UPDATE core.intervals
					SET status = $1, finished_at = $2, duration =$3
					WHERE id = $4;`,
					e.Status, e.FinishedAt, e.Duration, e.ID,
				); err != nil {
					return nil, fmt.Errorf("%s: %w", op, err)
				}
			case intervals.StartedEvent:
				if _, err := tx.ExecContext(ctx,
					`INSERT INTO core.intervals (id, equipment_id, status, category, started_at, finished_at, duration)
					VALUES($1, $2, $3, $4, $5, $6, $7);`,
					e.ID, e.EquipmentID, e.Status, e.Category, e.StartedAt, time.Time{}, 0,
				); err != nil {
					return nil, fmt.Errorf("%s: %w", op, err)
				}
			}
		}

		if err := tx.Commit(); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}

		return equipment.Events, nil
	}
}

type WorkstationIntervalStarter struct {
	logger *slog.Logger
	app    cqrs.CommandHandler
}

// StartInterval implements [workstation.ServerInterface].
func (wis *WorkstationIntervalStarter) StartInterval(w http.ResponseWriter, r *http.Request) {
	const op = "app.commands.start_interval.WorkstationIntervalStarter.StartInterval"
	log := wis.logger.With(slog.String("op", op),
		slog.String("method", r.Method),
		slog.String("path", r.URL.Path),
	)
	var req workstation.StartIntervalRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	cmd, err := NewStartIntervalCommand(
		intervals.ID(req.Id),
		equipment.ID(req.WorkstationId),
		intervals.Category(req.Category),
		req.StartedAt,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := wis.app.HandleCommand(r.Context(), cmd); err != nil {
		if errors.Is(err, intervals.ErrEquipmentNotExists) {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		log.ErrorContext(r.Context(), "failed to qualify downtime", slog.Any("error", err))
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
	log.InfoContext(r.Context(), "intervals started",
		slog.String("id", req.Id),
		slog.String("workstation_id", req.WorkstationId),
	)
}

func UseWorkststionIntervalStarter(app cqrs.App, db *sql.DB, logger *slog.Logger) *WorkstationIntervalStarter {
	app.OnCommand(commandTypeStartInterval, startIntervalCommandHandlerFunc(db))
	return &WorkstationIntervalStarter{logger, app}
}
