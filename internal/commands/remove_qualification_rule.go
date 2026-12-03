package commands

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/atmosone/cqrs"
	"github.com/atmosone/oee/internal/core/equipment"
	"github.com/atmosone/oee/internal/core/qualification"
	"github.com/atmosone/oee/internal/core/specifications"
)

const commandTypeRemoveQualificationRule = cqrs.CommandType("remove_qualification_rule")

type removeQualificationRuleCommand struct {
	equipmentID     equipment.ID
	specificationID specifications.ID
}

func (cmd removeQualificationRuleCommand) Type() cqrs.CommandType {
	return commandTypeRemoveQualificationRule
}

func NewRemoveQualificationRuleCommand(
	equipmentID equipment.ID,
	specificationID specifications.ID,
) (cqrs.Command, error) {
	return removeQualificationRuleCommand{equipmentID, specificationID}, nil
}

func removeQualificationRuleCommandHandlerFunc(db *sql.DB) cqrs.CommandHandlerFunc {
	return func(ctx context.Context, c cqrs.Command) ([]cqrs.Event, error) {
		const op = "app.commands.removeQualificationRuleCommandHandlerFunc"
		cmd := c.(removeQualificationRuleCommand)
		tx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted, ReadOnly: false})
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		defer tx.Rollback()
		equipment := &qualification.Equipment{
			Specifications: make(map[specifications.ID]qualification.Specification),
		}
		if err := tx.QueryRowContext(ctx,
			`SELECT id FROM core.equipment
			WHERE id = $1;`,
			cmd.equipmentID,
		).Scan(&equipment.ID); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil, qualification.ErrEquipmentNotExists
			}
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		rows, err := tx.QueryContext(ctx,
			`SELECT s.id, s.description, s.deprecated
			FROM core.specifications s
			JOIN core.qualification_rules qr
			ON s.id = qr.specification_id
			WHERE qr.equipment_id = $1;`,
			equipment.ID,
		)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		defer rows.Close()
		for rows.Next() {
			var specification qualification.Specification
			if err := rows.Scan(&specification.ID, &specification.Description, &specification.Deprecated); err != nil {
				return nil, fmt.Errorf("%s: %w", op, err)
			}
			equipment.Specifications[specification.ID] = specification
		}
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		rows.Close()
		if err := equipment.RemoveRule(cmd.specificationID); err != nil {
			return nil, err
		}
		for _, event := range equipment.Events {
			switch e := event.(type) {
			case qualification.RuleRemovedEvent:
				if _, err := tx.ExecContext(ctx,
					`DELETE FROM core.qualification_rules
					WHERE equipment_id = $1
					AND specification_id = $2;`,
					e.EquipmentID, e.SpecificationID,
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

func UseQualificationRuleRemover(app cqrs.App, db *sql.DB) {
	app.OnCommand(commandTypeRemoveQualificationRule, removeQualificationRuleCommandHandlerFunc(db))
}
