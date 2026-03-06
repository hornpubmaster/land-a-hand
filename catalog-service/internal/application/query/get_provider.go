package query

import (
	"context"
	"provider-service/internal/domain/provider"

	"github.com/google/uuid"
)

type GetProviderHandler struct {
	providers provider.Repository
}

func NewGetProviderHandler(providers provider.Repository) *GetProviderHandler {
	return &GetProviderHandler{providers: providers}
}

func (h *GetProviderHandler) Execute(ctx context.Context, id uuid.UUID) (*provider.Provider, error) {
	return h.providers.GetById(ctx, id)
}
