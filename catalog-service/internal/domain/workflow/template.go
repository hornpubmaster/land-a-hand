package workflow

import (
	"github.com/google/uuid"
)

type Template struct {
	ID         uuid.UUID
	OfferingID uuid.UUID
	Code       Code
	Name       Name
}

func New(offeringID uuid.UUID, code Code, name Name) *Template {
	return &Template{
		ID:         uuid.New(),
		OfferingID: offeringID,
		Code:       code,
		Name:       name,
	}
}
