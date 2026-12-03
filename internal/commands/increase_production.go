package commands

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/atmosone/cqrs"
	"github.com/atmosone/oee/internal/core/equipment"
	"github.com/atmosone/oee/internal/core/intervals"
	"github.com/atmosone/oee/internal/core/production"
)

const commandTypeIncreaseProduction = cqrs.CommandType("increase_production")

type increaseProductionCommand struct {
	equipmentID equipment.ID
	category    production.Category
	amount      production.Amount
}

func (cmd increaseProductionCommand) Type() cqrs.CommandType {
	return commandTypeIncreaseProduction
}

func NewIncreaseProductionCommand(
	equipmentID equipment.ID, category production.Category, amount production.Amount,
) (cqrs.Command, error) {
	return increaseProductionCommand{equipmentID, category, amount}, nil
}

func increaseProductionCommandHandlerFunc(db *sql.DB) cqrs.CommandHandlerFunc {
	return func(ctx context.Context, c cqrs.Command) ([]cqrs.Event, error) {
		const op = "app.commands.increaseProductionCommandHandlerFunc"
		cmd := c.(increaseProductionCommand)
		tx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted, ReadOnly: false})
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		defer tx.Rollback()
		equipment := &production.Equipment{
			Production: production.Production{
				Category: cmd.category,
			},
		}
		if err := tx.QueryRowContext(ctx,
			`SELECT id, units FROM core.equipment WHERE id = $1;`,
			cmd.equipmentID,
		).Scan(&equipment.ID, &equipment.Units); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil, production.ErrEquipmentNotExists
			}
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		if err := tx.QueryRowContext(ctx,
			`SELECT id, category FROM core.intervals
			WHERE status = $1
			AND equipment_id = $2;`,
			intervals.StatusActive, equipment.ID,
		).Scan(&equipment.Interval.ID, &equipment.Interval.Category); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil, production.ErrActiveIntervalNotFound
			}
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		if err := tx.QueryRowContext(ctx,
			`SELECT amount FROM core.production WHERE interval_id = $1 AND category = $2;`,
			equipment.Interval.ID, equipment.Production.Category,
		).Scan(&equipment.Production.Amount); err != nil {
			if !errors.Is(err, sql.ErrNoRows) {
				return nil, fmt.Errorf("%s: %w", op, err)
			}
		}
		if err := equipment.Increase(production.Production{
			Category: cmd.category,
			Amount:   cmd.amount,
		}); err != nil {
			return nil, err
		}
		for _, event := range equipment.Events {
			switch e := event.(type) {
			case production.IncreasedEvent:
				if _, err := tx.ExecContext(ctx,
					`INSERT INTO production (interval_id, category, amount) VALUES ($1, $2, $3)
					ON CONFLICT (interval_id, category) DO UPDATE SET amount = EXCLUDED.amount;`,
					e.IntervalID, e.Category, e.Amount,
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
