package postgres

import (
	"context"
	"errors"
	"fmt"
	"order-service/internal/domain/order"
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrOrderOperationFailed = errors.New("order operation failed")
	ErrOrderNotFound        = errors.New("order not found")
)

type OrderRepository struct {
	pool *pgxpool.Pool
}

func NewOrderRepository(pool *pgxpool.Pool) *OrderRepository {
	return &OrderRepository{pool: pool}
}

func (r *OrderRepository) GetByID(ctx context.Context, id uuid.UUID) (*order.Order, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT id, customer_id, provider_id, offering_id, current_position, created_at, updated_at
		FROM orders
		WHERE id = $1
	`, id)

	var (
		orderID         uuid.UUID
		customerID      uuid.UUID
		providerID      uuid.UUID
		offeringID      uuid.UUID
		currentPosition int32
		createdAt       time.Time
		updatedAt       time.Time
	)

	if err := row.Scan(&orderID, &customerID, &providerID, &offeringID, &currentPosition, &createdAt, &updatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("%w: %s", ErrOrderNotFound, id.String())
		}
		return nil, errors.Join(ErrOrderOperationFailed, err)
	}

	workflow, err := r.loadWorkflow(ctx, id)
	if err != nil {
		return nil, err
	}

	history, err := r.loadHistory(ctx, id)
	if err != nil {
		return nil, err
	}

	restored, err := order.Restore(orderID, customerID, providerID, offeringID, currentPosition, workflow, history, createdAt, updatedAt)
	if err != nil {
		return nil, errors.Join(ErrOrderOperationFailed, err)
	}

	return restored, nil
}

func (r *OrderRepository) ListByCustomerID(ctx context.Context, customerID uuid.UUID) ([]*order.Order, error) {
	rows, err := r.pool.Query(ctx, `SELECT id FROM orders WHERE customer_id = $1 ORDER BY created_at DESC`, customerID)
	if err != nil {
		return nil, errors.Join(ErrOrderOperationFailed, err)
	}
	defer rows.Close()

	ids := make([]uuid.UUID, 0)
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, errors.Join(ErrOrderOperationFailed, err)
		}
		ids = append(ids, id)
	}

	if err := rows.Err(); err != nil {
		return nil, errors.Join(ErrOrderOperationFailed, err)
	}

	orders := make([]*order.Order, 0, len(ids))
	for _, id := range ids {
		o, err := r.GetByID(ctx, id)
		if err != nil {
			return nil, err
		}
		orders = append(orders, o)
	}

	return orders, nil
}

func (r *OrderRepository) Save(ctx context.Context, o *order.Order) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return errors.Join(ErrOrderOperationFailed, err)
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `
		INSERT INTO orders (id, customer_id, provider_id, offering_id, current_position, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (id) DO UPDATE SET
			customer_id = excluded.customer_id,
			provider_id = excluded.provider_id,
			offering_id = excluded.offering_id,
			current_position = excluded.current_position,
			updated_at = excluded.updated_at
	`, o.ID, o.CustomerID, o.ProviderID, o.OfferingID, o.CurrentPosition, o.CreatedAt, o.UpdatedAt)
	if err != nil {
		return errors.Join(ErrOrderOperationFailed, err)
	}

	if _, err := tx.Exec(ctx, `DELETE FROM order_status_steps WHERE order_id = $1`, o.ID); err != nil {
		return errors.Join(ErrOrderOperationFailed, err)
	}

	for _, s := range o.Workflow {
		_, err := tx.Exec(ctx, `
			INSERT INTO order_status_steps (order_id, position, code, name)
			VALUES ($1, $2, $3, $4)
		`, o.ID, s.Position, s.Code, s.Name)
		if err != nil {
			return errors.Join(ErrOrderOperationFailed, err)
		}
	}

	if _, err := tx.Exec(ctx, `DELETE FROM order_status_history WHERE order_id = $1`, o.ID); err != nil {
		return errors.Join(ErrOrderOperationFailed, err)
	}

	for _, h := range o.History {
		_, err := tx.Exec(ctx, `
			INSERT INTO order_status_history (order_id, position, code, name, changed_at)
			VALUES ($1, $2, $3, $4, $5)
		`, o.ID, h.Position, h.Code, h.Name, h.ChangedAt)
		if err != nil {
			return errors.Join(ErrOrderOperationFailed, err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return errors.Join(ErrOrderOperationFailed, err)
	}

	return nil
}

func (r *OrderRepository) loadWorkflow(ctx context.Context, orderID uuid.UUID) ([]order.WorkflowStatus, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT position, code, name
		FROM order_status_steps
		WHERE order_id = $1
		ORDER BY position ASC
	`, orderID)
	if err != nil {
		return nil, errors.Join(ErrOrderOperationFailed, err)
	}
	defer rows.Close()

	workflow := make([]order.WorkflowStatus, 0)
	for rows.Next() {
		var s order.WorkflowStatus
		if err := rows.Scan(&s.Position, &s.Code, &s.Name); err != nil {
			return nil, errors.Join(ErrOrderOperationFailed, err)
		}
		workflow = append(workflow, s)
	}

	if err := rows.Err(); err != nil {
		return nil, errors.Join(ErrOrderOperationFailed, err)
	}

	return workflow, nil
}

func (r *OrderRepository) loadHistory(ctx context.Context, orderID uuid.UUID) ([]order.StatusHistoryItem, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT position, code, name, changed_at
		FROM order_status_history
		WHERE order_id = $1
		ORDER BY changed_at ASC
	`, orderID)
	if err != nil {
		return nil, errors.Join(ErrOrderOperationFailed, err)
	}
	defer rows.Close()

	history := make([]order.StatusHistoryItem, 0)
	for rows.Next() {
		var h order.StatusHistoryItem
		if err := rows.Scan(&h.Position, &h.Code, &h.Name, &h.ChangedAt); err != nil {
			return nil, errors.Join(ErrOrderOperationFailed, err)
		}
		history = append(history, h)
	}

	if err := rows.Err(); err != nil {
		return nil, errors.Join(ErrOrderOperationFailed, err)
	}

	sort.Slice(history, func(i, j int) bool {
		return history[i].ChangedAt.Before(history[j].ChangedAt)
	})

	return history, nil
}
