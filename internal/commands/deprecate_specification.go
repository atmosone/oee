package commands

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/atmosone/cqrs"
	"github.com/atmosone/oee/internal/core/specifications"
)

const commandTypeDeprecateSpecification = cqrs.CommandType("deprecate_specification")

type deprecateSpecificationCommand struct {
	id specifications.ID
}

func (cmd deprecateSpecificationCommand) Type() cqrs.CommandType {
	return commandTypeDeprecateSpecification
}

func NewDeprecateSpecificationCommand(id specifications.ID) (cqrs.Command, error) {
	return deprecateSpecificationCommand{id}, nil
}

func deprecateSpecificationCommandHandlerFunc(db *sql.DB) cqrs.CommandHandlerFunc {
	return func(ctx context.Context, c cqrs.Command) ([]cqrs.Event, error) {
		const op = "app.commands.deprecateSpecificationCommandHandlerFunc"
		cmd := c.(deprecateSpecificationCommand)
		tx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted, ReadOnly: false})
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		defer tx.Rollback()
		specification := &specifications.Specification{}
		if err := tx.QueryRowContext(ctx,
			`SELECT id, code, description, deprecated
			FROM core.specifications
			WHERE id = $1;`,
			cmd.id,
		).Scan(&specification.ID, &specification.Code,
			&specification.Description, &specification.Deprecated,
		); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil, specifications.ErrSpecificationNotFound
			}
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		if err := specification.Deprecate(); err != nil {
			return nil, err
		}
		for _, event := range specification.Events {
			switch e := event.(type) {
			case specifications.DeprecatedEvent:
				if _, err := tx.ExecContext(ctx,
					`UPDATE core.specifications
					SET deprecated = $1
					WHERE id = $2;`,
					e.Deprecated, e.ID,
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

func UseSpecificationDeprecator(app cqrs.App, db *sql.DB) {
	app.OnCommand(commandTypeDeprecateSpecification, deprecateSpecificationCommandHandlerFunc(db))
}
