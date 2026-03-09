package order

import (
	"sort"
	"time"

	"github.com/google/uuid"
)

type Order struct {
	ID              uuid.UUID
	CustomerID      uuid.UUID
	ProviderID      uuid.UUID
	OfferingID      uuid.UUID
	CurrentPosition int32
	Workflow        []WorkflowStatus
	History         []StatusHistoryItem
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

func New(customerID, providerID, offeringID uuid.UUID, workflow []WorkflowStatus, now time.Time) (*Order, error) {
	normalized, err := normalizeWorkflow(workflow)
	if err != nil {
		return nil, err
	}

	first := normalized[0]
	return &Order{
		ID:              uuid.New(),
		CustomerID:      customerID,
		ProviderID:      providerID,
		OfferingID:      offeringID,
		CurrentPosition: 0,
		Workflow:        normalized,
		History: []StatusHistoryItem{
			{
				Position:  first.Position,
				Code:      first.Code,
				Name:      first.Name,
				ChangedAt: now,
			},
		},
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

func Restore(
	id, customerID, providerID, offeringID uuid.UUID,
	currentPosition int32,
	workflow []WorkflowStatus,
	history []StatusHistoryItem,
	createdAt, updatedAt time.Time,
) (*Order, error) {
	normalized, err := normalizeWorkflow(workflow)
	if err != nil {
		return nil, err
	}

	if len(history) == 0 {
		status, err := statusByPosition(normalized, currentPosition)
		if err != nil {
			return nil, err
		}
		history = []StatusHistoryItem{{
			Position:  status.Position,
			Code:      status.Code,
			Name:      status.Name,
			ChangedAt: createdAt,
		}}
	}

	return &Order{
		ID:              id,
		CustomerID:      customerID,
		ProviderID:      providerID,
		OfferingID:      offeringID,
		CurrentPosition: currentPosition,
		Workflow:        normalized,
		History:         history,
		CreatedAt:       createdAt,
		UpdatedAt:       updatedAt,
	}, nil
}

func (o *Order) CurrentStatus() WorkflowStatus {
	status, _ := statusByPosition(o.Workflow, o.CurrentPosition)
	return status
}

func (o *Order) Advance(now time.Time) error {
	nextPosition := o.CurrentPosition + 1
	if nextPosition >= int32(len(o.Workflow)) {
		return ErrAlreadyAtFinalStatus
	}

	next, err := statusByPosition(o.Workflow, nextPosition)
	if err != nil {
		return err
	}

	o.CurrentPosition = nextPosition
	o.UpdatedAt = now
	o.History = append(o.History, StatusHistoryItem{
		Position:  next.Position,
		Code:      next.Code,
		Name:      next.Name,
		ChangedAt: now,
	})

	return nil
}

func normalizeWorkflow(workflow []WorkflowStatus) ([]WorkflowStatus, error) {
	if len(workflow) == 0 {
		return nil, ErrEmptyWorkflow
	}

	steps := make([]WorkflowStatus, len(workflow))
	copy(steps, workflow)

	sort.Slice(steps, func(i, j int) bool {
		return steps[i].Position < steps[j].Position
	})

	for i, step := range steps {
		if step.Code == "" {
			return nil, ErrEmptyStatusCode
		}
		if step.Name == "" {
			return nil, ErrEmptyStatusName
		}
		expectedPosition := int32(i)
		if step.Position != expectedPosition {
			if i > 0 && step.Position == steps[i-1].Position {
				return nil, ErrDuplicateStatusPosition
			}
			return nil, ErrNonSequentialWorkflow
		}
	}

	return steps, nil
}

func statusByPosition(workflow []WorkflowStatus, position int32) (WorkflowStatus, error) {
	for _, status := range workflow {
		if status.Position == position {
			return status, nil
		}
	}
	return WorkflowStatus{}, ErrNonSequentialWorkflow
}
