package commands

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/atmosone/cqrs"
	"github.com/atmosone/oee/internal/core/specifications"
)

const commandTypeCreateSpecification = cqrs.CommandType("create_specification")

type createSpecificationCommand struct {
	id          specifications.ID
	code        specifications.Code
	description specifications.Description
}

func (cmd createSpecificationCommand) Type() cqrs.CommandType {
	return commandTypeCreateSpecification
}

func NewCreateSpecificationCommand(
	id specifications.ID,
	code specifications.Code,
	description specifications.Description,
) (cqrs.Command, error) {
	return createSpecificationCommand{id, code, description}, nil
}

func createSpecificationCommandHandlerFunc(db *sql.DB) cqrs.CommandHandlerFunc {
	return func(ctx context.Context, c cqrs.Command) ([]cqrs.Event, error) {
		const op = "app.commands.createSpecificationCommandHandlerFunc"
		cmd := c.(createSpecificationCommand)
		specification := specifications.New(cmd.id, cmd.code, cmd.description)
		tx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted, ReadOnly: false})
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		defer tx.Rollback()
		var exists bool
		if err := tx.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM core.specifications WHERE id = $1);`,
			specification.ID,
		).Scan(&exists); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		if exists {
			return nil, specifications.ErrAlreadyExists
		}
		for _, event := range specification.Events {
			switch e := event.(type) {
			case specifications.CreatedEvent:
				if _, err := tx.ExecContext(ctx,
					`INSERT INTO core.specifications (id, code, description, deprecated) VALUES ($1, $2, $3, $4);`,
					e.ID, e.Code, e.Description, e.Deprecated,
				); err != nil {
					return nil, fmt.Errorf("%s: %w", op, err)
				}
			}
		}
		if err := tx.Commit(); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		return specification.Events, nil
	}
}

func UseSpecificationCreator(app cqrs.App, db *sql.DB) {
	app.OnCommand(commandTypeCreateSpecification, createSpecificationCommandHandlerFunc(db))
}
