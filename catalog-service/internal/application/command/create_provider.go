package command

import (
	"context"
	"provider-service/internal/domain/provider"
)

type CreateProviderHandler struct {
	providers provider.Repository
}

func NewCreateProviderHandler(providers provider.Repository) *CreateProviderHandler {
	return &CreateProviderHandler{providers: providers}
}

func (h *CreateProviderHandler) Execute(ctx context.Context, name string) (*provider.Provider, error) {
	parsedName, err := provider.NewName(name)
	if err != nil {
		return nil, err
	}

	p := provider.New(parsedName)
	if err := h.providers.Save(ctx, p); err != nil {
		return nil, err
	}

	return p, nil
}
