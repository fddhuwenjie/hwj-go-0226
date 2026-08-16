package roster

import "errors"

var (
	ErrInvalidInput      = errors.New("invalid input")
	ErrAlreadyExists     = errors.New("already exists")
	ErrNotFound          = errors.New("not found")
	ErrConstraint        = errors.New("schedule constraint violated")
	ErrCoverage          = errors.New("role coverage is incomplete")
	ErrSwapState         = errors.New("swap is not pending")
	ErrAssignmentMissing = errors.New("assignment not found")
)
