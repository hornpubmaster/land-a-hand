package postgres

import (
	"context"
	"errors"
	"fmt"
	"provider-service/internal/domain/offering"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrOfferingOperationFailed = errors.New("offering operation failed")
	ErrOfferingNotFound        = errors.New("offering not found")
)

type OfferingRepository struct {
	con *pgxpool.Pool
}

func NewOfferingRepository(pool *pgxpool.Pool) *OfferingRepository {
	return &OfferingRepository{con: pool}
}

func (r *OfferingRepository) GetById(ctx context.Context, id uuid.UUID) (*offering.Offering, error) {
	row := r.con.QueryRow(ctx, `SELECT provider_id, name, price FROM offering WHERE id = $1`, id)

	var providerID uuid.UUID
	var name string
	var price string

	err := row.Scan(&providerID, &name, &price)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("%w: %s", ErrOfferingNotFound, id.String())
		}
		return nil, errors.Join(ErrOfferingOperationFailed, err)
	}

	parsedPrice, err := offering.ParsePrice(price)
	if err != nil {
		return nil, errors.Join(ErrOfferingOperationFailed, err)
	}

	return &offering.Offering{
		ID:         id,
		ProviderID: providerID,
		Name:       offering.Name(name),
		Price:      parsedPrice,
	}, nil
}

func (r *OfferingRepository) GetAllByProviderId(ctx context.Context, providerID uuid.UUID) ([]*offering.Offering, error) {
	rows, err := r.con.Query(ctx, `SELECT id, name, price FROM offering WHERE provider_id = $1`, providerID)
	if err != nil {
		return nil, errors.Join(ErrOfferingOperationFailed, err)
	}

	defer rows.Close()

	result := make([]*offering.Offering, 0)
	for rows.Next() {
		var id uuid.UUID
		var name string
		var price string
		if err := rows.Scan(&id, &name, &price); err != nil {
			return nil, errors.Join(ErrOfferingOperationFailed, err)
		}

		parsedPrice, err := offering.ParsePrice(price)
		if err != nil {
			return nil, errors.Join(ErrOfferingOperationFailed, err)
		}

		result = append(result, &offering.Offering{
			ID:         id,
			ProviderID: providerID,
			Name:       offering.Name(name),
			Price:      parsedPrice,
		})
	}

	if err := rows.Err(); err != nil {
		return nil, errors.Join(ErrOfferingOperationFailed, err)
	}

	return result, nil
}

func (r *OfferingRepository) Save(ctx context.Context, o *offering.Offering) error {
	_, err := r.con.Exec(
		ctx,
		`INSERT INTO offering (id, provider_id, name, price) VALUES ($1, $2, $3, $4) ON CONFLICT (id) DO UPDATE SET name = excluded.name, price = excluded.price`,
		o.ID, o.ProviderID, o.Name, o.Price.String(),
	)
	if err != nil {
		return errors.Join(ErrOfferingOperationFailed, err)
	}
	return nil
}

func (r *OfferingRepository) Delete(ctx context.Context, o *offering.Offering) error {
	_, err := r.con.Exec(ctx, `DELETE FROM offering WHERE id = $1`, o.ID)
	if err != nil {
		return errors.Join(ErrOfferingOperationFailed, err)
	}

	return nil
}
