package workflow

import (
	"context"

	"github.com/google/uuid"
)

type Repository interface {
	GetById(context.Context, uuid.UUID) (*Template, error)
	GetByOfferingIdAndCode(context.Context, uuid.UUID, Code) (*Template, error)
	GetAllByOfferingId(context.Context, uuid.UUID) ([]*Template, error)
	Save(context.Context, *Template) error
	Delete(context.Context, *Template) error
}
