package workflow

import (
	"provider-service/internal/common"

	"github.com/google/uuid"
)

type Template struct {
	ID         uuid.UUID
	OfferingID uuid.UUID
	Code       Code
	Name       common.Name
}

func New(serviceId uuid.UUID, code Code, name common.Name) *Template {
	return &Template{
		ID:         uuid.New(),
		OfferingID: serviceId,
		Code:       code,
		Name:       name,
	}
}
