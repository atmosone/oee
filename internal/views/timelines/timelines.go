package timelines

import (
	"time"

	"github.com/atmosone/oee/internal/views/allocations"
	"github.com/atmosone/oee/pkg/openapi"
)

type Workshift struct {
	ID string
	allocations.Timeframe
}

type Equipment struct {
	ID   string
	Name string
}

type Interval struct {
	ID          string
	EquipmentID string
	Category    string
	allocations.Timeframe
}

type Timeline struct {
	Workshift Workshift
	Equipment []Equipment
	Intervals []Interval
}

// ToOpenAPI maps Timeline to Vis-Timeline library.
func (t Timeline) ToOpenAPI(now time.Time) openapi.Timeline {
	var timeline openapi.Timeline
	timeline.Min = t.Workshift.Start()
	timeline.Max = t.Workshift.Finish(now)
	for _, equipment := range t.Equipment {
		timeline.Groups = append(timeline.Groups, openapi.TimelineGroup{
			Id:      equipment.ID,
			Content: equipment.Name,
			Title:   equipment.Name,
		})
	}
	for _, interval := range t.Intervals {
		if intersection, ok := t.Workshift.Intersection(now, interval.Timeframe); ok {
			timeline.Items = append(timeline.Items, openapi.TimelineItem{
				Id:        interval.ID,
				Group:     interval.EquipmentID,
				ClassName: interval.Category,
				Start:     intersection.Start(),
				End:       intersection.Finish(now),
				Content:   intersection.Duration(now).String(),
				Title:     interval.Category,
			})
		}
	}
	return timeline
}
