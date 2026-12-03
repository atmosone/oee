package commands

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/atmosone/cqrs"
	"github.com/atmosone/oee/internal/core/lines"
)

const commandTypeCreateLine = cqrs.CommandType("create_line")

type createLineCommand struct {
	id   lines.ID
	name lines.Name
}

func (cmd createLineCommand) Type() cqrs.CommandType {
	return commandTypeCreateLine
}

func NewCreateLineCommand(
	id lines.ID,
	name lines.Name,
) (cqrs.Command, error) {
	return createLineCommand{id, name}, nil
}

func createLineCommandHandlerFunc(db *sql.DB) cqrs.CommandHandlerFunc {
	return func(ctx context.Context, c cqrs.Command) ([]cqrs.Event, error) {
		const op = "app.commands.createLineCommandHandlerFunc"
		cmd := c.(createLineCommand)
		line := lines.New(cmd.id, cmd.name)
		tx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted, ReadOnly: false})
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		defer tx.Rollback()
		var exists bool
		if err := tx.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM core.lines WHERE id = $1);`,
			line.ID,
		).Scan(&exists); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		if exists {
			return nil, lines.ErrLineAlreadyExists
		}
		for _, event := range line.Events {
			switch e := event.(type) {
			case lines.CreatedEvent:
				if _, err := tx.ExecContext(ctx,
					`INSERT INTO core.lines (id, name)
					VALUES ($1, $2);`,
					e.ID, e.Name,
				); err != nil {
					return nil, fmt.Errorf("%s: %w", op, err)
				}
			}
		}
		if err := tx.Commit(); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		return line.Events, nil
	}
}

func UseLineCreator(app cqrs.App, db *sql.DB) {
	app.OnCommand(commandTypeCreateLine, createLineCommandHandlerFunc(db))
}
