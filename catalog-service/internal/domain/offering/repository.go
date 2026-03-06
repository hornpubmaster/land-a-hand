package offering

import (
	"context"

	"github.com/google/uuid"
)

type Repository interface {
	GetById(context.Context, uuid.UUID) (*Offering, error)
	GetAllByProviderId(context.Context, uuid.UUID) ([]*Offering, error)
	Save(context.Context, *Offering) error
	Delete(context.Context, *Offering) error
}
