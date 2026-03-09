package main

import (
	"context"
	"log"
	"order-service/internal/bootstrap"
	grpctransport "order-service/internal/infrastructure/transport/grpc"
	"os"
	"os/signal"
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

	handler := grpctransport.NewOrderHandler(
		app.Commands.CreateOrder,
		app.Commands.AdvanceOrderStatus,
		app.Queries.GetOrder,
		app.Queries.ListOrdersByCustomer,
		app.Queries.ListOrderStatusHistory,
	)

	server := grpctransport.NewServer(handler)
	addr := os.Getenv("ORDER_GRPC_ADDR")
	if addr == "" {
		addr = ":50052"
	}

	if err := server.Start(ctx, addr); err != nil {
		log.Fatalf("grpc start error: %v", err)
	}
	defer func() {
		if err := server.Stop(); err != nil {
			log.Printf("grpc stop error: %v", err)
		}
	}()

	log.Printf("order-service is running on %s", addr)
	<-ctx.Done()
	log.Println("order-service is shutting down")
}
