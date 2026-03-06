package command

import (
	"context"
	"provider-service/internal/domain/offering"
	"provider-service/internal/domain/provider"

	"github.com/google/uuid"
)

type CreateOfferingHandler struct {
	providers provider.Repository
	offerings offering.Repository
}

func NewCreateOfferingHandler(providers provider.Repository, offerings offering.Repository) *CreateOfferingHandler {
	return &CreateOfferingHandler{
		providers: providers,
		offerings: offerings,
	}
}

func (h *CreateOfferingHandler) Execute(ctx context.Context, providerID uuid.UUID, name, price string) (*offering.Offering, error) {
	if _, err := h.providers.GetById(ctx, providerID); err != nil {
		return nil, err
	}

	parsedName, err := offering.NewName(name)
	if err != nil {
		return nil, err
	}

	parsedPrice, err := offering.ParsePrice(price)
	if err != nil {
		return nil, err
	}

	o := offering.New(providerID, parsedName, parsedPrice)
	if err := h.offerings.Save(ctx, o); err != nil {
		return nil, err
	}

	return o, nil
}
