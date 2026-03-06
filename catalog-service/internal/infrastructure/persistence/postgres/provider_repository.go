package postgres

import (
	"context"
	"errors"
	"fmt"
	"provider-service/internal/domain/provider"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrProviderOperationFailed = errors.New("provider operation failed")
	ErrProviderNotFound        = errors.New("provider not found")
)

type ProviderRepository struct {
	con *pgxpool.Pool
}

func NewProviderRepository(pool *pgxpool.Pool) *ProviderRepository {
	return &ProviderRepository{con: pool}
}

func (r *ProviderRepository) GetById(ctx context.Context, id uuid.UUID) (*provider.Provider, error) {
	row := r.con.QueryRow(ctx, "SELECT name FROM provider WHERE id = $1", id)

	var name string

	err := row.Scan(&name)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("%w: %s", ErrProviderNotFound, id.String())
		}
		return nil, errors.Join(ErrProviderOperationFailed, err)
	}

	return &provider.Provider{
		ID:   id,
		Name: provider.Name(name),
	}, nil
}

func (r *ProviderRepository) Save(ctx context.Context, p *provider.Provider) error {
	_, err := r.con.Exec(
		ctx,
		`INSERT INTO provider (id, name) VALUES ($1, $2) ON CONFLICT (id) DO UPDATE SET name = excluded.name`,
		p.ID, p.Name,
	)
	if err != nil {
		return errors.Join(ErrProviderOperationFailed, err)
	}
	return nil
}

func (r *ProviderRepository) Delete(ctx context.Context, p *provider.Provider) error {
	_, err := r.con.Exec(ctx, "DELETE FROM provider WHERE id = $1", p.ID)
	if err != nil {
		return errors.Join(ErrProviderOperationFailed, err)
	}

	return nil
}
