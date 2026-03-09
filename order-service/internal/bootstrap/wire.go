package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"order-service/internal/application/command"
	"order-service/internal/application/query"
	"order-service/internal/infrastructure/persistence/postgres"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrDBConfigMissing = errors.New("database configuration is missing")

type Commands struct {
	CreateOrder        *command.CreateOrderHandler
	AdvanceOrderStatus *command.AdvanceOrderStatusHandler
}

type Queries struct {
	GetOrder               *query.GetOrderHandler
	ListOrdersByCustomer   *query.ListOrdersByCustomerHandler
	ListOrderStatusHistory *query.ListOrderStatusHistoryHandler
}

type App struct {
	Pool     *pgxpool.Pool
	Commands Commands
	Queries  Queries
}

func New(ctx context.Context) (*App, error) {
	dsn, err := dbDSNFromEnv()
	if err != nil {
		return nil, err
	}

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, err
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}

	repo := postgres.NewOrderRepository(pool)

	return &App{
		Pool: pool,
		Commands: Commands{
			CreateOrder:        command.NewCreateOrderHandler(repo),
			AdvanceOrderStatus: command.NewAdvanceOrderStatusHandler(repo),
		},
		Queries: Queries{
			GetOrder:               query.NewGetOrderHandler(repo),
			ListOrdersByCustomer:   query.NewListOrdersByCustomerHandler(repo),
			ListOrderStatusHistory: query.NewListOrderStatusHistoryHandler(repo),
		},
	}, nil
}

func (a *App) Close() {
	if a == nil || a.Pool == nil {
		return
	}
	a.Pool.Close()
}

func dbDSNFromEnv() (string, error) {
	if dsn := os.Getenv("ORDER_DB_DSN"); dsn != "" {
		return dsn, nil
	}

	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	name := os.Getenv("DB")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")

	if host == "" {
		host = "db"
	}
	if port == "" {
		port = "5432"
	}

	if name == "" || user == "" || password == "" {
		return "", ErrDBConfigMissing
	}

	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		user,
		password,
		host,
		port,
		name,
	), nil
}
