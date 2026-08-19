package casefile

import (
	"modelevidenceops/internal/fault"
	"time"
)

func (value CaseFile) CanTransition(next Status) bool {
	if value.Status == next {
		return true
	}
	switch value.Status {
	case StatusReceived:
		return next == StatusSealed
	case StatusSealed:
		return next == StatusHeld
	case StatusHeld:
		return next == StatusExamining
	case StatusExamining:
		return next == StatusDisclosed
	case StatusDisclosed:
		return next == StatusClosed
	default:
		return false
	}
}

func (value CaseFile) Transition(next Status, now time.Time) (CaseFile, error) {
	validation := newTransitionValidation(value.Status, next, value.UpdatedAt, now)
	if err := validation.Validate(); err != nil {
		return CaseFile{}, err
	}
	if !value.CanTransition(next) {
		return CaseFile{}, fault.New(fault.CodePrecondition, "casefile.transition", "status transition skips a required evidence stage")
	}
	result := value.Clone()
	result.Status = next
	result.Version++
	result.UpdatedAt = now.UTC()
	return result, nil
}

func (value CaseFile) CheckVersion(expected int64) error {
	if expected < 1 {
		return fault.New(fault.CodeInvalid, "casefile.version", "expected version must be positive")
	}
	if value.Version != expected {
		return fault.New(fault.CodeConflict, "casefile.version", "record version changed")
	}
	return nil
}
