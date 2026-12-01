package views

import "time"

type Timeline struct {
	ID    string
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}

type TimelineGroup struct {
	ID        string `json:"group"`
	ClassName string `json:"className"`
	Content   string `json:"content"`
}

type TimelineItem struct {
	ID         string    `json:"id"`
	TimelineID string    `json:"timeline"`
	GroupID    string    `json:"group"`
	ClassName  string    `json:"className"`
	Content    string    `json:"content"`
	Start      time.Time `json:"start"`
	End        time.Time `json:"end"`
}
