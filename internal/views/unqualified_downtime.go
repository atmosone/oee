package views

import "time"

type UnqualifiedDowntime struct {
	ID         string        `json:"id"`
	Duration   time.Duration `json:"duration"`
	StartedAt  time.Time     `json:"started_at"`
	FinishedAt time.Time     `json:"finished_at"`
}
