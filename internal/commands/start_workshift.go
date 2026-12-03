package commands

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/atmosone/cqrs"
	"github.com/atmosone/oee/internal/core/workshifts"
)

const commandTypeStartWorkshift = cqrs.CommandType("start_workshift")

type startWorkshiftCommand struct {
	id        workshifts.ID
	name      workshifts.Name
	startedAt time.Time
}

func (cmd startWorkshiftCommand) Type() cqrs.CommandType {
	return commandTypeStartWorkshift
}

func NewStartWorkshiftCommand(
	id workshifts.ID,
	name workshifts.Name,
	startedAt time.Time,
) (cqrs.Command, error) {
	return startWorkshiftCommand{id, name, startedAt}, nil
}

func startWorkshiftCommandHandlerFunc(db *sql.DB) cqrs.CommandHandlerFunc {
	return func(ctx context.Context, c cqrs.Command) ([]cqrs.Event, error) {
		const op = "app.commands.startWorkshiftCommandHandlerFunc"
		cmd := c.(startWorkshiftCommand)
		tx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted, ReadOnly: false})
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		defer tx.Rollback()
		changeover := &workshifts.Changeover{}
		var active workshifts.Workshift
		if err := tx.QueryRowContext(ctx,
			`SELECT id, name, status, started_at, finished_at, duration
			FROM core.workshifts
		 	WHERE status = $1;`,
			workshifts.StatusActive,
		).Scan(&active.ID, &active.Name, &active.Status,
			&active.StartedAt, &active.FinishedAt, &active.Duration,
		); err != nil {
			if !errors.Is(err, sql.ErrNoRows) {
				return nil, fmt.Errorf("%s: %w", op, err)
			}
		} else {
			changeover.Active = &active
		}
		if err := changeover.Start(cmd.id, cmd.name, cmd.startedAt); err != nil {
			return nil, err
		}
		for _, event := range changeover.Events {
			switch e := event.(type) {
			case workshifts.StartedEvent:
				if _, err := tx.ExecContext(ctx,
					`INSERT INTO core.workshifts (id, name, status, started_at, finished_at, duration)
					VALUES ($1, $2, $3, $4, $5, $6);`,
					e.ID, e.Name, e.Status, e.StartedAt, time.Time{}, 0,
				); err != nil {
					return nil, fmt.Errorf("%s: %w", op, err)
				}
			case workshifts.FinishedEvent:
				if _, err := tx.ExecContext(ctx,
					`UPDATE core.workshifts SET status = $1, finished_at = $2, duration = $3
					WHERE id = $4;`,
					e.Status, e.FinishedAt, e.Duration, e.ID,
				); err != nil {
					return nil, fmt.Errorf("%s: %w", op, err)
				}
			}
		}
		if err := tx.Commit(); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		return changeover.Events, nil
	}
}

func UseWorkshiftStarter(app cqrs.App, db *sql.DB) {
	app.OnCommand(commandTypeStartWorkshift, startWorkshiftCommandHandlerFunc(db))
}
