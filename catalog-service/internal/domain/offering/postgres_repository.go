package offering

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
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

func (r *PostgresRepository) GetById(ctx context.Context, id uuid.UUID) (*Offering, error) {
	row := r.con.QueryRow(ctx, `SELECT providerId, name, price FROM offering WHERE id = $1`, id)

	var providerId, name, price string

	err := row.Scan(providerId, name, price)
	if err != nil {
		return nil, errors.Join(ErrFailed, err)
	}

	return &Offering{
		ID:         id,
		ProviderID: uuid.MustParse(providerId),
		Name:       Name(name),
		Price:      ParsePrice(price),
	}, nil
}

func (r *PostgresRepository) GetAllByProviderId(ctx context.Context, providerId uuid.UUID) ([]*Offering, error) {
	rows, err := r.con.Query(ctx, `SELECT id, name, price FROM offering WHERE providerId = $1`, providerId)
	if err != nil {
		return nil, errors.Join(ErrFailed, err)
	}

	defer rows.Close()

	o := make([]*Offering, rows.CommandTag().RowsAffected())
	for rows.Next() {
		var id, name, price string
		if err := rows.Scan(id, name, price); err != nil {
			return nil, errors.Join(ErrFailed, err)
		}
		o[] = &Offering{
			ID:         uuid.MustParse(id),
			ProviderID: providerId,
			Name:       Name(name),
			Price:      ParsePrice(price),
		}
	}

	return o, nil
}

func (r *PostgresRepository) Save(ctx context.Context, o *Offering) error {
	_, err := r.con.Exec(
		ctx,
		`INSERT INTO offering (id, providerId, name, price) VALUES ($1, $2, $3, $4) ON CONFLICT (id) DO UPDATE SET name = excluded.name, price = excluded.price`,
		o.ID, o.ProviderID, o.Name,
	)
	if err != nil {
		return errors.Join(ErrFailed, err)
	}
	return nil
}

func (r *PostgresRepository) Delete(ctx context.Context, o *Offering) error {
	r.con.BeginTx(ctx, pgx.TxOptions{})
	_, err := r.con.Exec(ctx, `DELETE FROM status WHERE id = $1`, o.ID)
	if err != nil {
		return errors.Join(ErrFailed, err)
	}

	return nil
}
