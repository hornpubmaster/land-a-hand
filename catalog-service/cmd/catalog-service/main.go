package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"provider-service/internal/bootstrap"
	grpctransport "provider-service/internal/infrastructure/transport/grpc"
	"syscall"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	app, err := bootstrap.New(ctx)
	if err != nil {
		log.Fatalf("bootstrap error: %v", err)
	}
	defer app.Close()

	handler := grpctransport.NewCatalogHandler(
		app.Commands.CreateProvider,
		app.Commands.CreateOffering,
		app.Commands.CreateWorkflowTemplate,
		app.Queries.GetProvider,
		app.Queries.ListOfferings,
		app.Queries.ListWorkflowTemplates,
	)

	server := grpctransport.NewServer(handler)
	addr := os.Getenv("CATALOG_GRPC_ADDR")
	if addr == "" {
		addr = ":50051"
	}

	if err := server.Start(ctx, addr); err != nil {
		log.Fatalf("grpc start error: %v", err)
	}
	defer func() {
		if err := server.Stop(); err != nil {
			log.Printf("grpc stop error: %v", err)
		}
	}()

	log.Printf("catalog-service is running on %s", addr)
	<-ctx.Done()
	log.Println("catalog-service is shutting down")
}
