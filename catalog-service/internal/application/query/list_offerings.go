package query

import (
	"context"
	"provider-service/internal/domain/offering"

	"github.com/google/uuid"
)

type ListOfferingsHandler struct {
	offerings offering.Repository
}

func NewListOfferingsHandler(offerings offering.Repository) *ListOfferingsHandler {
	return &ListOfferingsHandler{offerings: offerings}
}

func (h *ListOfferingsHandler) Execute(ctx context.Context, providerID uuid.UUID) ([]*offering.Offering, error) {
	return h.offerings.GetAllByProviderId(ctx, providerID)
}
