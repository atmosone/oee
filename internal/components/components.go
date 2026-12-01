package components

import (
	"database/sql"
	"log/slog"

	"github.com/atmosone/cqrs"
	"github.com/atmosone/oee/internal/adapters/postgres"
	"github.com/atmosone/oee/internal/projections"
	"github.com/atmosone/oee/internal/queries"
)

// UseTimeline - installs timelines server component to [cqrs.App] instance.
func UseTimelines(app cqrs.App, logger *slog.Logger, db *sql.DB) error {
	if err := postgres.MigrateTimelinesSchema(db); err != nil {
		return err
	}
	app.Build(projections.NewTimelineProjection(logger, postgres.NewTimelinesProjectionStore(db)))
	app.OnQuery(queries.QueryTypeTimeline, queries.Timeline(postgres.NewTimelineStore(db)))
	return nil
}
