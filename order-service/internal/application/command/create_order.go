package command

import (
	"context"
	"order-service/internal/domain/order"
	"time"

	"github.com/google/uuid"
)

type CreateOrderHandler struct {
	repo order.Repository
	now  func() time.Time
}

func NewCreateOrderHandler(repo order.Repository) *CreateOrderHandler {
	return &CreateOrderHandler{
		repo: repo,
		now:  time.Now,
	}
}

func (h *CreateOrderHandler) Execute(
	ctx context.Context,
	customerID uuid.UUID,
	providerID uuid.UUID,
	offeringID uuid.UUID,
	workflow []order.WorkflowStatus,
) (*order.Order, error) {
	o, err := order.New(customerID, providerID, offeringID, workflow, h.now().UTC())
	if err != nil {
		return nil, err
	}

	if err := h.repo.Save(ctx, o); err != nil {
		return nil, err
	}

	return o, nil
}
