package query

import (
	"context"
	"provider-service/internal/domain/workflow"

	"github.com/google/uuid"
)

type ListWorkflowTemplatesHandler struct {
	workflows workflow.Repository
}

func NewListWorkflowTemplatesHandler(workflows workflow.Repository) *ListWorkflowTemplatesHandler {
	return &ListWorkflowTemplatesHandler{workflows: workflows}
}

func (h *ListWorkflowTemplatesHandler) Execute(ctx context.Context, offeringID uuid.UUID) ([]*workflow.Template, error) {
	return h.workflows.GetAllByOfferingId(ctx, offeringID)
}
