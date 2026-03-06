package postgres

import (
	"context"
	"errors"
	"fmt"
	"provider-service/internal/domain/workflow"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrWorkflowOperationFailed = errors.New("workflow operation failed")
	ErrTemplateNotFound        = errors.New("template not found")
)

type WorkflowRepository struct {
	con *pgxpool.Pool
}

func NewWorkflowRepository(pool *pgxpool.Pool) *WorkflowRepository {
	return &WorkflowRepository{con: pool}
}

func (r *WorkflowRepository) GetById(ctx context.Context, id uuid.UUID) (*workflow.Template, error) {
	row := r.con.QueryRow(ctx, "SELECT offering_id, code, name FROM template WHERE id = $1", id)

	var offeringID uuid.UUID
	var code string
	var name string

	err := row.Scan(&offeringID, &code, &name)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("%w: %s", ErrTemplateNotFound, id.String())
		}
		return nil, errors.Join(ErrWorkflowOperationFailed, err)
	}

	return &workflow.Template{
		ID:         id,
		OfferingID: offeringID,
		Code:       workflow.Code(code),
		Name:       workflow.Name(name),
	}, nil
}

func (r *WorkflowRepository) GetByOfferingIdAndCode(ctx context.Context, offeringID uuid.UUID, code workflow.Code) (*workflow.Template, error) {
	row := r.con.QueryRow(ctx, "SELECT id, name FROM template WHERE offering_id = $1 AND code = $2", offeringID, code)

	var id uuid.UUID
	var name string

	err := row.Scan(&id, &name)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("%w: offering_id=%s code=%s", ErrTemplateNotFound, offeringID.String(), code)
		}
		return nil, errors.Join(ErrWorkflowOperationFailed, err)
	}

	return &workflow.Template{
		ID:         id,
		OfferingID: offeringID,
		Code:       code,
		Name:       workflow.Name(name),
	}, nil
}

func (r *WorkflowRepository) GetAllByOfferingId(ctx context.Context, offeringID uuid.UUID) ([]*workflow.Template, error) {
	rows, err := r.con.Query(ctx, "SELECT id, code, name FROM template WHERE offering_id = $1", offeringID)
	if err != nil {
		return nil, errors.Join(ErrWorkflowOperationFailed, err)
	}

	defer rows.Close()

	result := make([]*workflow.Template, 0)
	for rows.Next() {
		var id uuid.UUID
		var code string
		var name string
		if err := rows.Scan(&id, &code, &name); err != nil {
			return nil, errors.Join(ErrWorkflowOperationFailed, err)
		}

		result = append(result, &workflow.Template{
			ID:         id,
			OfferingID: offeringID,
			Code:       workflow.Code(code),
			Name:       workflow.Name(name),
		})
	}

	if err := rows.Err(); err != nil {
		return nil, errors.Join(ErrWorkflowOperationFailed, err)
	}

	return result, nil
}

func (r *WorkflowRepository) Save(ctx context.Context, s *workflow.Template) error {
	_, err := r.con.Exec(
		ctx,
		`INSERT INTO template (id, offering_id, code, name) VALUES ($1, $2, $3, $4) ON CONFLICT (id) DO UPDATE SET name = excluded.name`,
		s.ID, s.OfferingID, s.Code, s.Name,
	)
	if err != nil {
		return errors.Join(ErrWorkflowOperationFailed, err)
	}
	return nil
}

func (r *WorkflowRepository) Delete(ctx context.Context, s *workflow.Template) error {
	_, err := r.con.Exec(ctx, "DELETE FROM template WHERE id = $1", s.ID)
	if err != nil {
		return errors.Join(ErrWorkflowOperationFailed, err)
	}

	return nil
}
