package order

import (
	"context"

	"github.com/google/uuid"
)

type Repository interface {
	GetByID(context.Context, uuid.UUID) (*Order, error)
	ListByCustomerID(context.Context, uuid.UUID) ([]*Order, error)
	Save(context.Context, *Order) error
}
