package provider

import (
	"context"

	"github.com/google/uuid"
)

type Repository interface {
	GetById(context.Context, uuid.UUID) (*Provider, error)
	Save(context.Context, *Provider) error
	Delete(context.Context, *Provider) error
}
