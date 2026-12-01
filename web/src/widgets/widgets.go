package widgets

import (
	"database/sql"
	"log/slog"

	"github.com/atmosone/oee/web/src/widgets/quality"
)

func InstallQualityMetricsWidget(logger *slog.Logger, db *sql.DB) (*quality.Widget, error) {
	if err := quality.Migrate(db); err != nil {
		return nil, err
	}
	return quality.New(logger, quality.NewStore(db)), nil
}
