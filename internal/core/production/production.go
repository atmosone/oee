package production

import (
	"errors"
	"fmt"
	"time"

	"github.com/atmosone/cqrs"
	"github.com/atmosone/oee/internal/core/equipment"
	"github.com/atmosone/oee/internal/core/intervals"
)

var ErrEquipmentNotExists = errors.New("production: equipment not exists")
var ErrActiveIntervalNotFound = errors.New("production: active interval not found")
var ErrValidationFailed = errors.New("production: validation failed")
var ErrNoProductionInterval = errors.New("production: no production interval")

type ActiveInterval struct {
	ID       intervals.ID
	Category intervals.Category
}

type Category string

const (
	CategoryGood   Category = "good"
	CategoryDefect Category = "defect"
)

type Amount int64

type Production struct {
	Category Category
	Amount   Amount
}

func NewProduction(category Category, amount Amount) (Production, error) {
	if category != CategoryGood && category != CategoryDefect {
		return Production{}, fmt.Errorf("%w (unknown category: %s)", ErrValidationFailed, category)
	}
	if amount < 0 {
		return Production{}, fmt.Errorf("%w (negative production value)", ErrValidationFailed)
	}
	return Production{Category: category, Amount: amount}, nil
}

func (p Production) Add(other Production) (Production, error) {
	if p.Category != other.Category {
		return Production{}, fmt.Errorf("%w (category mismatch)", ErrValidationFailed)
	}
	return Production{Amount: p.Amount + other.Amount, Category: p.Category}, nil
}

type Equipment struct {
	ID         equipment.ID
	Units      equipment.Units
	Interval   ActiveInterval
	Production Production
	Events     []cqrs.Event
}

func (e *Equipment) Increase(growth Production) error {
	if e.Interval.Category != intervals.CategoryWorktime {
		return ErrNoProductionInterval
	}
	if growth.Amount == 0 {
		return nil
	}
	next, err := e.Production.Add(growth)
	if err != nil {
		return err
	}
	e.Production = next
	e.Events = append(e.Events, IncreasedEvent{
		IntervalID:  string(e.Interval.ID),
		EquipmentID: string(e.ID),
		Category:    string(e.Production.Category),
		Units:       string(e.Units),
		Amount:      int64(e.Production.Amount),
		Growth:      int64(growth.Amount),
		IncreasedAt: time.Now().UTC(),
	})
	return nil
}

const (
	EventTypeIncreased = cqrs.EventType("production_increased")
)

type IncreasedEvent struct {
	IntervalID  string    `json:"interval_id"`
	EquipmentID string    `json:"equipment_id"`
	Category    string    `json:"category"`
	Units       string    `json:"units"`
	Amount      int64     `json:"amount"`
	Growth      int64     `json:"growth"`
	IncreasedAt time.Time `json:"increased_at"`
}

func (e IncreasedEvent) Type() cqrs.EventType {
	return EventTypeIncreased
}
