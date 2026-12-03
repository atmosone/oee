package commands

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/atmosone/cqrs"
	"github.com/atmosone/oee/internal/core/equipment"
	"github.com/atmosone/oee/internal/core/lines"
)

const commandTypeMoveEquipmentInLine = cqrs.CommandType("move_equipment_in_line")

type moveEquipmentInLineCommand struct {
	lineID      lines.ID
	equipmentID equipment.ID
	direction   lines.Direction
}

func (cmd moveEquipmentInLineCommand) Type() cqrs.CommandType {
	return commandTypeMoveEquipmentInLine
}

func NewMoveEquipmentInLineCommand(
	lineID lines.ID, equipmentID equipment.ID, direction lines.Direction,
) (cqrs.Command, error) {
	return moveEquipmentInLineCommand{lineID, equipmentID, direction}, nil
}

func moveEquipmentInLineCommandHandlerFunc(db *sql.DB) cqrs.CommandHandlerFunc {
	return func(ctx context.Context, c cqrs.Command) ([]cqrs.Event, error) {
		const op = "app.commands.moveEquipmentInLineCommandHandlerFunc"
		cmd := c.(moveEquipmentInLineCommand)
		tx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted, ReadOnly: false})
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		defer tx.Rollback()
		line := &lines.Line{}
		if err := tx.QueryRowContext(ctx,
			`SELECT id, name FROM core.lines WHERE id = $1;`,
			cmd.lineID,
		).Scan(&line.ID, &line.Name); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil, lines.ErrLineNotFound
			}
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		rows, err := tx.QueryContext(ctx,
			`SELECT equipment_id
			FROM core.lines_equipment
			WHERE line_id = $1
			ORDER BY position ASC;`,
			line.ID,
		)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		defer rows.Close()
		for rows.Next() {
			var equipmentID equipment.ID
			if err := rows.Scan(&equipmentID); err != nil {
				return nil, fmt.Errorf("%s: %w", op, err)
			}
			line.Equipment = append(line.Equipment, equipmentID)
		}
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		if err := line.MoveEquipment(cmd.equipmentID, cmd.direction); err != nil {
			return nil, err
		}
		for _, event := range line.Events {
			switch e := event.(type) {
			case lines.EquipmentMovedEvent:
				if _, err := tx.ExecContext(ctx,
					`UPDATE core.lines_equipment
					SET position = $1
					WHERE line_id = $2
					AND equipment_id = $3;`,
					e.Position, e.ID, e.EquipmentID,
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
