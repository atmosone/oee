package commands

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/atmosone/cqrs"
	"github.com/atmosone/oee/internal/core/intervals"
	"github.com/atmosone/oee/internal/core/qualification"
	"github.com/atmosone/oee/internal/core/specifications"
	"github.com/atmosone/oee/pkg/openapi/workstation"
)

const commandTypeQualifyDowntime = cqrs.CommandType("qualify_downtime")

type qualifyDowntimeCommand struct {
	downtimeID      intervals.ID
	specificationID specifications.ID
	modification    qualification.Modification
	comment         qualification.Comment
}

func (cmd qualifyDowntimeCommand) Type() cqrs.CommandType {
	return commandTypeQualifyDowntime
}

func NewQualifyDowntimeCommand(
	downtimeID intervals.ID,
	specificationID specifications.ID,
	modification qualification.Modification,
	comment qualification.Comment,
) (cqrs.Command, error) {
	return qualifyDowntimeCommand{downtimeID, specificationID, modification, comment}, nil
}

func qualifyDowntimeCommandHandlerFunc(db *sql.DB) cqrs.CommandHandlerFunc {
	return func(ctx context.Context, c cqrs.Command) ([]cqrs.Event, error) {
		const op = "app.commands.qualifyDowntimeCommandHandlerFunc"
		cmd := c.(qualifyDowntimeCommand)
		tx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted, ReadOnly: false})
		if err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		defer tx.Rollback()
		downtime := &qualification.Downtime{}
		if err := tx.QueryRowContext(ctx,
			`SELECT id, equipment_id, status, category
			FROM core.intervals
			WHERE id = $1;`,
			cmd.downtimeID,
		).Scan(&downtime.ID, &downtime.EquipmentID,
			&downtime.Status, &downtime.Category,
		); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil, qualification.ErrDowntimeNotExists
			}
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		var downtimeQualification qualification.Qualification
		if err := tx.QueryRowContext(ctx,
			`SELECT specification_id, modification, comment
			FROM core.downtime_qualifications
			WHERE downtime_id = $1;`,
			downtime.ID,
		).Scan(&downtimeQualification.SpecificationID,
			&downtimeQualification.Modification,
			&downtimeQualification.Comment,
		); err != nil {
			if !errors.Is(err, sql.ErrNoRows) {
				return nil, fmt.Errorf("%s: %w", op, err)
			}
		} else {
			downtime.Qualification = &downtimeQualification
		}
		equipment := &qualification.Equipment{
			Specifications: make(map[specifications.ID]qualification.Specification),
		}
		if err := tx.QueryRowContext(ctx,
			`SELECT id
			FROM core.equipment
			WHERE id = $1;`,
			downtime.EquipmentID,
		).Scan(&equipment.ID); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil, qualification.ErrEquipmentNotExists
			}
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		rows, err := tx.QueryContext(ctx,
			`SELECT s.id, s.depreсated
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
			if err := rows.Scan(&specification.ID, &specification.Deprecated); err != nil {
				return nil, fmt.Errorf("%s: %w", op, err)
			}
			equipment.Specifications[specification.ID] = specification
		}
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		rows.Close()
		if err := equipment.QualifyDowntime(downtime,
			cmd.specificationID,
			cmd.modification,
			cmd.comment,
		); err != nil {
			return nil, err
		}
		for _, event := range equipment.Events {
			switch e := event.(type) {
			case qualification.DowntimeQualifiedEvent:
				if _, err := tx.ExecContext(ctx,
					`INSERT INTO core.downtime_qualifications (downtime_id, specification_id, modification, comment)
					VALUES ($1, $2, $3, $4);`,
					e.DowntimeID, e.SpecificationID, e.Modification, e.Comment,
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

type WorkstationDowntimeQualifier struct {
	logger *slog.Logger
	app    cqrs.CommandHandler
}

// QualifyDowntime implements [workstation.ServerInterface].
func (wdq *WorkstationDowntimeQualifier) QualifyDowntime(w http.ResponseWriter, r *http.Request) {
	const op = "app.commands.qualify_downtime.WorkstationDowntimeQualifier.QualifyDowntime"
	log := wdq.logger.With(slog.String("op", op),
		slog.String("method", r.Method),
		slog.String("path", r.URL.Path),
	)
	var req workstation.QualifyDowntimeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	cmd, err := NewQualifyDowntimeCommand(
		intervals.ID(req.DowntimeId),
		specifications.ID(req.ReasonId),
		qualification.Modification(req.Modification),
		qualification.Comment(req.Comment),
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := wdq.app.HandleCommand(r.Context(), cmd); err != nil {
		if errors.Is(err, qualification.ErrDowntimeAlreadyQualified) {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		log.ErrorContext(r.Context(), "failed to qualify downtime", slog.Any("error", err))
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
	log.InfoContext(r.Context(), "downtime qualified", slog.String("downtime_id", req.DowntimeId))
}

func UseWorkstationDowntimeQualifier(app cqrs.App, db *sql.DB, logger *slog.Logger) *WorkstationDowntimeQualifier {
	app.OnCommand(commandTypeQualifyDowntime, qualifyDowntimeCommandHandlerFunc(db))
	return &WorkstationDowntimeQualifier{logger, app}
}
