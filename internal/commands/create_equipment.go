package commands

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/atmosone/cqrs"
	"github.com/atmosone/oee/internal/core/equipment"
)

const commandTypeCreateEquipment = cqrs.CommandType("create_equipment")

type createEquipmentCommand struct {
	id       equipment.ID
	name     equipment.Name
	units    equipment.Units
	category equipment.Category
}

func (cmd createEquipmentCommand) Type() cqrs.CommandType {
	return commandTypeCreateEquipment
}

func NewCreateEquipmentCommand(
	id equipment.ID, name equipment.Name, units equipment.Units, category equipment.Category,
) (cqrs.Command, error) {
	return createEquipmentCommand{id, name, units, category}, nil
}

func createEquipmentCommandHandlerFunc(db *sql.DB) cqrs.CommandHandlerFunc {
	return func(ctx context.Context, c cqrs.Command) ([]cqrs.Event, error) {
		const op = "app.commands.createEquipmentCommandHandlerFunc"
		cmd := c.(createEquipmentCommand)
		eq := equipment.New(cmd.id, cmd.name, cmd.units, cmd.category)
		tx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted, ReadOnly: false})
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		defer tx.Rollback()
		var exists bool
		if err := tx.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM core.equipment WHERE id = $1);`,
			eq.ID,
		).Scan(&exists); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		if exists {
			return nil, equipment.ErrEquipmentAlreadyExists
		}
		for _, event := range eq.Events {
			switch e := event.(type) {
			case equipment.CreatedEvent:
				if _, err := tx.ExecContext(ctx,
					`INSERT INTO core.equipment (id, name, units, category) VALUES ($1, $2, $3, $4);`,
					e.ID, e.Name, e.Units, e.Category,
				); err != nil {
					return nil, fmt.Errorf("%s: %w", op, err)
				}
			}
		}
		if err := tx.Commit(); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		return eq.Events, nil
	}
}

func UseEquipmentCreator(app cqrs.App, db *sql.DB) {
	app.OnCommand(commandTypeCreateEquipment, createEquipmentCommandHandlerFunc(db))
}
