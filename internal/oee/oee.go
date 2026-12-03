package oee

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/atmosone/cqrs"
	"github.com/atmosone/oee/internal/api"
	"github.com/atmosone/oee/internal/commands"
	"github.com/atmosone/oee/internal/config"
	"github.com/atmosone/oee/internal/queries"
	"github.com/atmosone/oee/pkg/openapi/workstation"
	_ "github.com/lib/pq"
)

//go:embed schema.sql
var schema string

type OEE struct {
	app         cqrs.App
	db          *sql.DB
	logger      *slog.Logger
	workstation *http.Server
}

func (oee *OEE) upDatabase(config config.Postgres) error {
	db, err := sql.Open("postgres", config.DSN)
	if err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		db.Close()
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(schema); err != nil {
		db.Close()
		return err
	}
	if err := tx.Commit(); err != nil {
		db.Close()
		return err
	}
	oee.db = db
	return nil
}

func (oee *OEE) upLogger(config config.Logger) {
	oee.logger = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: config.Level,
	}))
}

func (oee *OEE) upWorkstationServer(config config.Server) {
	router := http.NewServeMux()
	oee.workstation = &http.Server{
		Addr: fmt.Sprintf(":%d", config.Port),
		Handler: workstation.HandlerWithOptions(
			api.WorkstationHandler{
				WorkstationIntervalStarter:   commands.UseWorkststionIntervalStarter(oee.app, oee.db, oee.logger),
				WorkstationDowntimeQualifier: commands.UseWorkstationDowntimeQualifier(oee.app, oee.db, oee.logger),
				WorkstationMetaReader:        queries.UseWorkstationMetaReader(oee.app, oee.db, oee.logger),
				WorkstationStateReader:       queries.UseWorkstationStateReader(oee.app, oee.db, oee.logger),
				WorkstationSessionReader:     queries.UseWorkstationSessionReader(oee.app, oee.db, oee.logger),
				WorkstationReasonsReader:     queries.UseWorkstationReasonsReader(oee.app, oee.db, oee.logger),
				WorkstationDowntimesReader:   queries.UseWorkstationDowntimesReader(oee.app, oee.db, oee.logger, queries.DefaultWorkstationDowntimeThreshold),
			},
			workstation.StdHTTPServerOptions{
				BaseRouter: router,
				BaseURL:    fmt.Sprintf("%s/api", config.Base),
			},
		),
	}
}
func (oee *OEE) HandleCommand(ctx context.Context, command cqrs.Command) error {
	return oee.app.HandleCommand(ctx, command)
}

func (oee *OEE) HandleQuery(ctx context.Context, query cqrs.Query) (cqrs.Result, error) {
	return oee.app.HandleQuery(ctx, query)
}

func (oee *OEE) OnEvent(et cqrs.EventType, ehf cqrs.EventHandlerFunc) {
	oee.app.OnEvent(et, ehf)
}

func (oee *OEE) Run() error { return oee.workstation.ListenAndServe() }

func (oee *OEE) Close() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	oee.app.Close()
	oee.db.Close()
	oee.workstation.Shutdown(ctx)
}

func New(config config.Config) (*OEE, error) {
	oee := &OEE{app: cqrs.New()}
	oee.upLogger(config.Logger)
	if err := oee.upDatabase(config.Postgres); err != nil {
		return nil, err
	}
	oee.upWorkstationServer(config.Workstation)
	return oee, nil
}
