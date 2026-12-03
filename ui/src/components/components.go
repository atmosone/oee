package components

import (
	"database/sql"
	"log/slog"

	"github.com/atmosone/cqrs"
	"github.com/atmosone/oee/internal/adapters/postgres"
	"github.com/atmosone/oee/internal/commands"
	"github.com/atmosone/oee/internal/queries"
	equipmentcreator "github.com/atmosone/oee/ui/src/components/equipment_creator"
	equipmentlist "github.com/atmosone/oee/ui/src/components/equipment_list"
	linecreator "github.com/atmosone/oee/ui/src/components/line_creator"
)

func UseEquipmentCreator(app cqrs.App, logger *slog.Logger, db *sql.DB) *equipmentcreator.Handler {
	app.OnCommand(commands.CommandTypeCreateEquipment, commands.CreateEquipment(postgres.NewEquipmentSaver(db)))
	return equipmentcreator.New(app, logger)
}

func UseLineCreator(app cqrs.App, logger *slog.Logger, db *sql.DB) *linecreator.Handler {
	app.OnCommand(commands.CommandTypeCreateLine, commands.CreateLine(postgres.NewLineSaver(db)))
	return linecreator.New(app, logger)
}

func UseEquipmentList(app cqrs.App, logger *slog.Logger, db *sql.DB) *equipmentlist.Handler {
	app.OnQuery(queries.QueryTypeEquipmentList, queries.EquipmentList(postgres.NewEquipmentListStore(db)))
	return equipmentlist.New(app, logger)
}
