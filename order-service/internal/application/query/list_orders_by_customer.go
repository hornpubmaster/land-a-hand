package query

import (
	"context"
	"order-service/internal/domain/order"

	"github.com/google/uuid"
)

type ListOrdersByCustomerHandler struct {
	repo order.Repository
}

func NewListOrdersByCustomerHandler(repo order.Repository) *ListOrdersByCustomerHandler {
	return &ListOrdersByCustomerHandler{repo: repo}
}

func (h *ListOrdersByCustomerHandler) Execute(ctx context.Context, customerID uuid.UUID) ([]*order.Order, error) {
	return h.repo.ListByCustomerID(ctx, customerID)
}
