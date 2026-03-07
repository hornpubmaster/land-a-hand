package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"os"
	"provider-service/internal/application/command"
	"provider-service/internal/application/query"
	"provider-service/internal/infrastructure/persistence/postgres"

	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrDBConfigMissing = errors.New("database configuration is missing")

type Commands struct {
	CreateProvider         *command.CreateProviderHandler
	CreateOffering         *command.CreateOfferingHandler
	CreateWorkflowTemplate *command.CreateWorkflowTemplateHandler
}

type Queries struct {
	GetProvider           *query.GetProviderHandler
	ListOfferings         *query.ListOfferingsHandler
	ListWorkflowTemplates *query.ListWorkflowTemplatesHandler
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

	providerRepo := postgres.NewProviderRepository(pool)
	offeringRepo := postgres.NewOfferingRepository(pool)
	workflowRepo := postgres.NewWorkflowRepository(pool)

	return &App{
		Pool: pool,
		Commands: Commands{
			CreateProvider:         command.NewCreateProviderHandler(providerRepo),
			CreateOffering:         command.NewCreateOfferingHandler(providerRepo, offeringRepo),
			CreateWorkflowTemplate: command.NewCreateWorkflowTemplateHandler(offeringRepo, workflowRepo),
		},
		Queries: Queries{
			GetProvider:           query.NewGetProviderHandler(providerRepo),
			ListOfferings:         query.NewListOfferingsHandler(offeringRepo),
			ListWorkflowTemplates: query.NewListWorkflowTemplatesHandler(workflowRepo),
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
	if dsn := os.Getenv("CATALOG_DB_DSN"); dsn != "" {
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
