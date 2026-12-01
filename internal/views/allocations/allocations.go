package allocations

import (
	"time"
)

type Timeframe struct {
	StartedAt  time.Time `json:"started_at"`
	FinishedAt time.Time `json:"finished_at"`
}

func (i Timeframe) Start() time.Time { return i.StartedAt }

func (i Timeframe) Finish(now time.Time) time.Time {
	if i.FinishedAt.IsZero() {
		return now
	}
	return i.FinishedAt
}

func (i Timeframe) Duration(now time.Time) time.Duration {
	d := i.Finish(now).Sub(i.StartedAt)
	if d < 0 {
		return 0
	}
	return d
}

func (i Timeframe) Intersection(now time.Time, other Timeframe) (Timeframe, bool) {
	var start, finish time.Time
	if i.Start().After(other.Start()) {
		start = i.Start()
	} else {
		start = other.Start()
	}
	if i.Finish(now).Before(other.Finish(now)) {
		finish = i.Finish(now)
	} else {
		finish = other.Finish(now)
	}
	if !finish.After(start) {
		return Timeframe{}, false
	}
	return Timeframe{
		StartedAt:  start,
		FinishedAt: finish,
	}, true
}

func (i Timeframe) Allocation(now time.Time, other Timeframe) time.Duration {
	inter, ok := i.Intersection(now, other)
	if !ok {
		return 0
	}
	return inter.Duration(now)
}

type Workshift struct {
	ID string
	Timeframe
}

type Interval struct {
	ID string
	Timeframe
}

type Allocation struct {
	WorkshiftID string
	IntervalID  string
	Allocation  time.Duration
}
