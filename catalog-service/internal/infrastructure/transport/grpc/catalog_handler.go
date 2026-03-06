package grpc

import (
	"provider-service/internal/application/command"
	"provider-service/internal/application/query"
)

type CatalogHandler struct {
	createProvider *command.CreateProviderHandler
	createOffering *command.CreateOfferingHandler
	createTemplate *command.CreateWorkflowTemplateHandler
	getProvider    *query.GetProviderHandler
	listOfferings  *query.ListOfferingsHandler
}

func NewCatalogHandler(
	createProvider *command.CreateProviderHandler,
	createOffering *command.CreateOfferingHandler,
	createTemplate *command.CreateWorkflowTemplateHandler,
	getProvider *query.GetProviderHandler,
	listOfferings *query.ListOfferingsHandler,
) *CatalogHandler {
	return &CatalogHandler{
		createProvider: createProvider,
		createOffering: createOffering,
		createTemplate: createTemplate,
		getProvider:    getProvider,
		listOfferings:  listOfferings,
	}
}
