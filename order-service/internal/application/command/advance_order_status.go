package command

import (
	"context"
	"time"

	"github.com/google/uuid"
)

import "order-service/internal/domain/order"

type AdvanceOrderStatusHandler struct {
	repo order.Repository
	now  func() time.Time
}

func NewAdvanceOrderStatusHandler(repo order.Repository) *AdvanceOrderStatusHandler {
	return &AdvanceOrderStatusHandler{
		repo: repo,
		now:  time.Now,
	}
}

func (h *AdvanceOrderStatusHandler) Execute(ctx context.Context, orderID uuid.UUID) (*order.Order, error) {
	o, err := h.repo.GetByID(ctx, orderID)
	if err != nil {
		return nil, err
	}

	if err := o.Advance(h.now().UTC()); err != nil {
		return nil, err
	}

	if err := h.repo.Save(ctx, o); err != nil {
		return nil, err
	}

	return o, nil
}
