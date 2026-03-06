package main

import (
	"context"
	"log"
	"os/signal"
	"provider-service/internal/bootstrap"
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

	log.Println("catalog-service is running")
	<-ctx.Done()
	log.Println("catalog-service is shutting down")
}
