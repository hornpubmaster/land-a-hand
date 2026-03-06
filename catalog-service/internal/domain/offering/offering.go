package offering

import (
	"github.com/google/uuid"
)

type Offering struct {
	ID         uuid.UUID
	ProviderID uuid.UUID
	Name       Name
	Price      Price
}

func New(providerId uuid.UUID, name Name, price Price) *Offering {
	return &Offering{
		ID:         uuid.New(),
		ProviderID: providerId,
		Name:       name,
		Price:      price,
	}
}
