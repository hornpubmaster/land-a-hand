package provider

import (
	"github.com/google/uuid"
)

type Provider struct {
	ID   uuid.UUID
	Name Name
}

func New(name Name) *Provider {
	return &Provider{
		ID:   uuid.New(),
		Name: name,
	}
}
