package queries

import (
	"time"

	"github.com/atmosone/cqrs"
	"github.com/atmosone/oee/pkg/openapi"
)

const (
	QueryTypeLinesList               = cqrs.QueryType("lines_list")
	QueryTypeLineTopology            = cqrs.QueryType("line_topology")
	QueryTypeCurrentWorkshift        = cqrs.QueryType("current_workshift")
	QueryTypeCurrentInterval         = cqrs.QueryType("current_interval")
	QueryTypeCurrentIntervalsList    = cqrs.QueryType("current_intervals_list")
	QueryTypeEquipmentTimeline       = cqrs.QueryType("equipment_timelime")
	QueryTypeUnqualifiedDowntimes    = cqrs.QueryType("unqualified_downtimes")
	QueryTypeEquipmentSpecifications = cqrs.QueryType("equipment_specifications")
	QueryTypeWorkshiftsList          = cqrs.QueryType("workshifts_list")
	QueryTypeLineMetrics             = cqrs.QueryType("line_metrics")
	QueryTypeWorkshiftTimeline       = cqrs.QueryType("workshift_timeline")
)

type LinesListQuery struct{}

func (q LinesListQuery) Type() cqrs.QueryType {
	return QueryTypeLinesList
}

type LineTopologyQuery struct {
	openapi.LineTopologyParams
}

func (q LineTopologyQuery) Type() cqrs.QueryType {
	return QueryTypeLineTopology
}

type CurrentWorkshiftQuery struct{}

func (q CurrentWorkshiftQuery) Type() cqrs.QueryType {
	return QueryTypeCurrentWorkshift
}

type CurrentIntervalQuery struct {
	openapi.CurrentIntervalParams
}

func (q CurrentIntervalQuery) Type() cqrs.QueryType {
	return QueryTypeCurrentInterval
}

type CurrentIntervalsListQuery struct{}

func (q CurrentIntervalsListQuery) Type() cqrs.QueryType {
	return QueryTypeCurrentIntervalsList
}

type EquipmentTimelineQuery struct {
	WorkshiftID string
	EquipmentID string
}

func (q EquipmentTimelineQuery) Type() cqrs.QueryType {
	return QueryTypeEquipmentTimeline
}

type UnqualifiedDowntimesQuery struct {
	WorkshiftID string
	EquipmentID string
}

func (q UnqualifiedDowntimesQuery) Type() cqrs.QueryType {
	return QueryTypeUnqualifiedDowntimes
}

type EquipmentSpecificationsQuery struct {
	EquipmentID string
}

func (q EquipmentSpecificationsQuery) Type() cqrs.QueryType {
	return QueryTypeEquipmentSpecifications
}

type WorkshiftsListQuery struct {
	Start time.Time
	End   time.Time
}

func (q WorkshiftsListQuery) Type() cqrs.QueryType {
	return QueryTypeWorkshiftsList
}

type LineMetricsQuery struct {
	LineID      string
	WorkshiftID string
}

func (q LineMetricsQuery) Type() cqrs.QueryType {
	return QueryTypeLineMetrics
}

type WorkshiftTimelineQuery struct {
	WorkshiftID string
	LineID      string
}

func (q WorkshiftTimelineQuery) Type() cqrs.QueryType {
	return QueryTypeWorkshiftTimeline
}
