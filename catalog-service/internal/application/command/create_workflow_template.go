package command

import (
	"context"
	"provider-service/internal/domain/offering"
	"provider-service/internal/domain/workflow"

	"github.com/google/uuid"
)

type CreateWorkflowTemplateHandler struct {
	offerings offering.Repository
	workflows workflow.Repository
}

func NewCreateWorkflowTemplateHandler(offerings offering.Repository, workflows workflow.Repository) *CreateWorkflowTemplateHandler {
	return &CreateWorkflowTemplateHandler{
		offerings: offerings,
		workflows: workflows,
	}
}

func (h *CreateWorkflowTemplateHandler) Execute(ctx context.Context, offeringID uuid.UUID, code, name string) (*workflow.Template, error) {
	if _, err := h.offerings.GetById(ctx, offeringID); err != nil {
		return nil, err
	}

	parsedCode, err := workflow.NewCode(code)
	if err != nil {
		return nil, err
	}

	parsedName, err := workflow.NewName(name)
	if err != nil {
		return nil, err
	}

	t := workflow.New(offeringID, parsedCode, parsedName)
	if err := h.workflows.Save(ctx, t); err != nil {
		return nil, err
	}

	return t, nil
}
