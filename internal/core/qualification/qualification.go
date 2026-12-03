package qualification

import (
	"errors"

	"github.com/atmosone/cqrs"
	"github.com/atmosone/oee/internal/core/equipment"
	"github.com/atmosone/oee/internal/core/intervals"
	"github.com/atmosone/oee/internal/core/specifications"
)

var (
	ErrEquipmentNotExists         = errors.New("qualification: equipment not exists")
	ErrSpecificationNotFound      = errors.New("qualification: specification not found")
	ErrDowntimeNotExists          = errors.New("qualifications: downtime not exists")
	ErrEquipmentConflict          = errors.New("qualification: equipment conflict")
	ErrUnknownModification        = errors.New("qualification: unknown modification")
	ErrForbiddenSpecification     = errors.New("qualification: forbidden specification")
	ErrSpecificationNotExists     = errors.New("qualification: specification not exits")
	ErrDeprecatedSpecification    = errors.New("qualification: deprecated specification")
	ErrDowntimeNotFinishedYet     = errors.New("qualification: downtime not finished yet")
	ErrSpecificationAlreadyExists = errors.New("qualification: specification already exists")
	ErrDowntimeAlreadyQualified   = errors.New("qualification: downtime already qualified")
)

type Downtime struct {
	ID            intervals.ID
	EquipmentID   equipment.ID
	Status        intervals.Status
	Category      intervals.Category
	Qualification *Qualification
}

type Qualification struct {
	SpecificationID specifications.ID
	Modification    Modification
	Comment         Comment
}

func (d Downtime) IsFinished() bool {
	return d.Status == intervals.StatusFinished
}

type Specification struct {
	ID          specifications.ID
	Description specifications.Description
	Deprecated  bool
}

func (s Specification) IsDeprecated() bool {
	return s.Deprecated
}

type Equipment struct {
	ID             equipment.ID
	Specifications map[specifications.ID]Specification
	Events         []cqrs.Event
}

func (e *Equipment) RemoveRule(specificationID specifications.ID) error {
	specification, ok := e.Specifications[specificationID]
	if !ok {
		return ErrSpecificationNotExists
	}
	delete(e.Specifications, specification.ID)
	e.Events = append(e.Events, RuleRemovedEvent{
		EquipmentID:     string(e.ID),
		SpecificationID: string(specification.ID),
	})
	return nil
}

func (e *Equipment) CreateRule(specification Specification) error {
	if specification.Deprecated {
		return ErrDeprecatedSpecification
	}
	if _, ok := e.Specifications[specification.ID]; ok {
		return ErrSpecificationAlreadyExists
	}
	e.Specifications[specification.ID] = specification
	e.Events = append(e.Events, RuleCreatedEvent{
		EquipmentID:              string(e.ID),
		SpecificationID:          string(specification.ID),
		SpecificationDescription: string(specification.Description),
	})
	return nil
}

type Comment string

type Modification string

const (
	ModificationPlanned   = Modification("planned")
	ModificationUnplanned = Modification("unplanned")
)

func (e *Equipment) QualifyDowntime(
	downtime *Downtime,
	specificationID specifications.ID,
	modification Modification,
	comment Comment,
) error {
	if downtime.Qualification != nil {
		return ErrDowntimeAlreadyQualified
	}
	if downtime.EquipmentID != e.ID {
		return ErrEquipmentConflict
	}
	if !downtime.IsFinished() {
		return ErrDowntimeNotFinishedYet
	}

	if specification, ok := e.Specifications[specificationID]; !ok {
		return ErrForbiddenSpecification
	} else if specification.IsDeprecated() {
		return ErrDeprecatedSpecification
	}

	downtime.Qualification = &Qualification{
		SpecificationID: specificationID,
		Modification:    modification,
		Comment:         comment,
	}

	e.Events = append(e.Events, DowntimeQualifiedEvent{
		DowntimeID:      string(downtime.ID),
		SpecificationID: string(specificationID),
		Modification:    string(modification),
		Comment:         string(comment),
	})
	return nil
}
