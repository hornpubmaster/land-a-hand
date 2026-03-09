package query

import (
	"context"
	"order-service/internal/domain/order"

	"github.com/google/uuid"
)

type ListOrderStatusHistoryHandler struct {
	repo order.Repository
}

func NewListOrderStatusHistoryHandler(repo order.Repository) *ListOrderStatusHistoryHandler {
	return &ListOrderStatusHistoryHandler{repo: repo}
}

func (h *ListOrderStatusHistoryHandler) Execute(ctx context.Context, orderID uuid.UUID) ([]order.StatusHistoryItem, error) {
	o, err := h.repo.GetByID(ctx, orderID)
	if err != nil {
		return nil, err
	}
	return o.History, nil
}
