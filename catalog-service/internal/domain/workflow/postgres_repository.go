package workflow

import (
	"context"
	"errors"
	"provider-service/internal/common"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrFailed                = errors.New("operation failed")
	ErrExistsWithDifferentId = errors.New("trying to change code/providerId or that combination exists with different id")
)

type PostgresRepository struct {
	con *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{con: pool}
}

func (r *PostgresRepository) GetById(ctx context.Context, id uuid.UUID) (*Template, error) {
	row := r.con.QueryRow(ctx, "SELECT offeringId, code, name FROM status WHERE id = $1", id)

	var offeringId, code, name string

	err := row.Scan(offeringId, code, name)
	if err != nil {
		return nil, errors.Join(ErrFailed, err)
	}

	return &Template{
		ID:         id,
		OfferingID: uuid.MustParse(offeringId),
		Code:       Code(code),
		Name:       common.Name(name),
	}, nil
}

func (r *PostgresRepository) GetByOfferingIdAndCode(ctx context.Context, offeringId uuid.UUID, code Code) (*Template, error) {
	row := r.con.QueryRow(ctx, "SELECT id, name FROM status WHERE offeringId = $1 AND code = $2", offeringId, code)

	var id, name string

	err := row.Scan(id, name)
	if err != nil {
		return nil, errors.Join(ErrFailed, err)
	}

	return &Template{
		ID:         uuid.MustParse(id),
		OfferingID: offeringId,
		Code:       code,
		Name:       common.Name(name),
	}, nil
}

func (r *PostgresRepository) GetAllByOfferingId(ctx context.Context, offeringId uuid.UUID) ([]*Template, error) {
	rows, err := r.con.Query(ctx, "SELECT id, code, name FROM status WHERE offeringId = $1", offeringId)
	if err != nil {
		return nil, errors.Join(ErrFailed, err)
	}

	defer rows.Close()

	s := make([]*Template, rows.CommandTag().RowsAffected())
	for rows.Next() {
		var id, code, name string
		if err := rows.Scan(id, code, name); err != nil {
			return nil, errors.Join(ErrFailed, err)
		}
		s[] = &Template{
			ID:         uuid.MustParse(id),
			OfferingID: offeringId,
			Code:       Code(code),
			Name:       common.Name(name),
		}
	}

	return s, nil
}

func (r *PostgresRepository) Save(ctx context.Context, s *Template) error {
	_, err := r.con.Exec(
		ctx,
		`INSERT INTO status (id, offeringId, code, name) VALUES ($1, $2, $3, $4) ON CONFLICT (id) DO UPDATE SET name = excluded.name`,
		s.OfferingID, s.Code, s.Name,
	)
	if err != nil {
		return errors.Join(ErrFailed, err)
	}
	return nil
}

func (r *PostgresRepository) Delete(ctx context.Context, s *Template) error {
	_, err := r.con.Exec(ctx, "DELETE FROM status WHERE id = $1 AND id = $2", s.ID)
	if err != nil {
		return errors.Join(ErrFailed, err)
	}

	return nil
}
