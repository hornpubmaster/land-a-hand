package grpc

import (
	"context"
	"errors"
	"provider-service/internal/application/command"
	"provider-service/internal/application/query"
	"provider-service/internal/domain/offering"
	"provider-service/internal/domain/provider"
	"provider-service/internal/domain/workflow"
	postgresrepo "provider-service/internal/infrastructure/persistence/postgres"
	catalogv1 "provider-service/proto/catalog/v1"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type CatalogHandler struct {
	catalogv1.UnimplementedCatalogServiceServer

	createProvider *command.CreateProviderHandler
	createOffering *command.CreateOfferingHandler
	createTemplate *command.CreateWorkflowTemplateHandler
	getProvider    *query.GetProviderHandler
	listOfferings  *query.ListOfferingsHandler
	listTemplates  *query.ListWorkflowTemplatesHandler
}

func NewCatalogHandler(
	createProvider *command.CreateProviderHandler,
	createOffering *command.CreateOfferingHandler,
	createTemplate *command.CreateWorkflowTemplateHandler,
	getProvider *query.GetProviderHandler,
	listOfferings *query.ListOfferingsHandler,
	listTemplates *query.ListWorkflowTemplatesHandler,
) *CatalogHandler {
	return &CatalogHandler{
		createProvider: createProvider,
		createOffering: createOffering,
		createTemplate: createTemplate,
		getProvider:    getProvider,
		listOfferings:  listOfferings,
		listTemplates:  listTemplates,
	}
}

func (h *CatalogHandler) CreateProvider(ctx context.Context, req *catalogv1.CreateProviderRequest) (*catalogv1.CreateProviderResponse, error) {
	p, err := h.createProvider.Execute(ctx, req.GetName())
	if err != nil {
		return nil, mapError(err)
	}

	return &catalogv1.CreateProviderResponse{
		Provider: providerToProto(p),
	}, nil
}

func (h *CatalogHandler) GetProvider(ctx context.Context, req *catalogv1.GetProviderRequest) (*catalogv1.GetProviderResponse, error) {
	id, err := parseUUID(req.GetId(), "id")
	if err != nil {
		return nil, err
	}

	p, err := h.getProvider.Execute(ctx, id)
	if err != nil {
		return nil, mapError(err)
	}

	return &catalogv1.GetProviderResponse{
		Provider: providerToProto(p),
	}, nil
}

func (h *CatalogHandler) CreateOffering(ctx context.Context, req *catalogv1.CreateOfferingRequest) (*catalogv1.CreateOfferingResponse, error) {
	providerID, err := parseUUID(req.GetProviderId(), "provider_id")
	if err != nil {
		return nil, err
	}

	o, err := h.createOffering.Execute(ctx, providerID, req.GetName(), req.GetPrice())
	if err != nil {
		return nil, mapError(err)
	}

	return &catalogv1.CreateOfferingResponse{
		Offering: offeringToProto(o),
	}, nil
}

func (h *CatalogHandler) ListOfferings(ctx context.Context, req *catalogv1.ListOfferingsRequest) (*catalogv1.ListOfferingsResponse, error) {
	providerID, err := parseUUID(req.GetProviderId(), "provider_id")
	if err != nil {
		return nil, err
	}

	offerings, err := h.listOfferings.Execute(ctx, providerID)
	if err != nil {
		return nil, mapError(err)
	}

	items := make([]*catalogv1.Offering, 0, len(offerings))
	for _, o := range offerings {
		items = append(items, offeringToProto(o))
	}

	return &catalogv1.ListOfferingsResponse{Offerings: items}, nil
}

func (h *CatalogHandler) CreateWorkflowTemplate(ctx context.Context, req *catalogv1.CreateWorkflowTemplateRequest) (*catalogv1.CreateWorkflowTemplateResponse, error) {
	offeringID, err := parseUUID(req.GetOfferingId(), "offering_id")
	if err != nil {
		return nil, err
	}

	t, err := h.createTemplate.Execute(ctx, offeringID, req.GetCode(), req.GetName())
	if err != nil {
		return nil, mapError(err)
	}

	return &catalogv1.CreateWorkflowTemplateResponse{
		Template: templateToProto(t),
	}, nil
}

func (h *CatalogHandler) ListWorkflowTemplates(ctx context.Context, req *catalogv1.ListWorkflowTemplatesRequest) (*catalogv1.ListWorkflowTemplatesResponse, error) {
	offeringID, err := parseUUID(req.GetOfferingId(), "offering_id")
	if err != nil {
		return nil, err
	}

	templates, err := h.listTemplates.Execute(ctx, offeringID)
	if err != nil {
		return nil, mapError(err)
	}

	items := make([]*catalogv1.WorkflowTemplate, 0, len(templates))
	for _, t := range templates {
		items = append(items, templateToProto(t))
	}

	return &catalogv1.ListWorkflowTemplatesResponse{Templates: items}, nil
}

func parseUUID(raw string, field string) (uuid.UUID, error) {
	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil, status.Errorf(codes.InvalidArgument, "invalid %s", field)
	}
	return id, nil
}

func mapError(err error) error {
	switch {
	case errors.Is(err, provider.ErrNameTooShort),
		errors.Is(err, provider.ErrNameTooLong),
		errors.Is(err, offering.ErrNameTooShort),
		errors.Is(err, offering.ErrNameTooLong),
		errors.Is(err, offering.ErrIncorrectPriceFormat),
		errors.Is(err, offering.ErrTooManyKopeks),
		errors.Is(err, workflow.ErrCodeTooShort),
		errors.Is(err, workflow.ErrCodeTooLong),
		errors.Is(err, workflow.ErrCodeInvalidCharacter),
		errors.Is(err, workflow.ErrNameTooShort),
		errors.Is(err, workflow.ErrNameTooLong):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, postgresrepo.ErrProviderNotFound),
		errors.Is(err, postgresrepo.ErrOfferingNotFound),
		errors.Is(err, postgresrepo.ErrTemplateNotFound):
		return status.Error(codes.NotFound, err.Error())
	default:
		return status.Error(codes.Internal, "internal error")
	}
}

func providerToProto(p *provider.Provider) *catalogv1.Provider {
	return &catalogv1.Provider{
		Id:   p.ID.String(),
		Name: p.Name.String(),
	}
}

func offeringToProto(o *offering.Offering) *catalogv1.Offering {
	return &catalogv1.Offering{
		Id:         o.ID.String(),
		ProviderId: o.ProviderID.String(),
		Name:       o.Name.String(),
		Price:      o.Price.String(),
	}
}

func templateToProto(t *workflow.Template) *catalogv1.WorkflowTemplate {
	return &catalogv1.WorkflowTemplate{
		Id:         t.ID.String(),
		OfferingId: t.OfferingID.String(),
		Code:       string(t.Code),
		Name:       t.Name.String(),
	}
}
