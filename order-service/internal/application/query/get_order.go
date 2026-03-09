package query

import (
	"context"
	"order-service/internal/domain/order"

	"github.com/google/uuid"
)

type GetOrderHandler struct {
	repo order.Repository
}

func NewGetOrderHandler(repo order.Repository) *GetOrderHandler {
	return &GetOrderHandler{repo: repo}
}

func (h *GetOrderHandler) Execute(ctx context.Context, id uuid.UUID) (*order.Order, error) {
	return h.repo.GetByID(ctx, id)
}
