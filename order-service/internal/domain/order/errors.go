package order

import "errors"

var (
	ErrEmptyWorkflow           = errors.New("workflow statuses are required")
	ErrDuplicateStatusPosition = errors.New("duplicate workflow status position")
	ErrNonSequentialWorkflow   = errors.New("workflow statuses must have sequential positions starting from 0")
	ErrEmptyStatusCode         = errors.New("workflow status code is required")
	ErrEmptyStatusName         = errors.New("workflow status name is required")
	ErrAlreadyAtFinalStatus    = errors.New("order is already at final status")
)
