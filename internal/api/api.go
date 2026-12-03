package api

import (
	"github.com/atmosone/oee/internal/commands"
	"github.com/atmosone/oee/internal/queries"
)

type WorkstationHandler struct {
	*commands.WorkstationIntervalStarter
	*commands.WorkstationDowntimeQualifier
	*queries.WorkstationMetaReader
	*queries.WorkstationStateReader
	*queries.WorkstationSessionReader
	*queries.WorkstationReasonsReader
	*queries.WorkstationDowntimesReader
}
