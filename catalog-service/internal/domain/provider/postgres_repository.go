package provider

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrFailed = errors.New("operation failed")
)

type PostgresRepository struct {
	con *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{con: pool}
}

func (r *PostgresRepository) GetById(ctx context.Context, id uuid.UUID) (*Provider, error) {
	row := r.con.QueryRow(ctx, "SELECT name FROM provider WHERE id = $1", id)

	var name string

	err := row.Scan(name)
	if err != nil {
		return nil, errors.Join(ErrFailed, err)
	}

	return &Provider{
		ID:   id,
		Name: Name(name),
	}, nil
}

func (r *PostgresRepository) Save(ctx context.Context, p *Provider) error {
	_, err := r.con.Exec(
		ctx,
		`INSERT INTO provider (id, name) VALUES ($1, $2) ON CONFLICT DO UPDATE SET name = excluded.name`,
		p.ID, p.Name,
	)
	if err != nil {
		return errors.Join(ErrFailed, err)
	}
	return nil
}

func (r *PostgresRepository) Delete(ctx context.Context, p *Provider) error {
	_, err := r.con.Exec(ctx, "DELETE FROM provider WHERE id = $1", p.ID)
	if err != nil {
		return errors.Join(ErrFailed, err)
	}

	return nil
}
