// Orders Service: заказы пользователей и их статусы.
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"vyshmarket/orders/internal/broker"
	"vyshmarket/orders/internal/handler"
	"vyshmarket/orders/internal/model"
	"vyshmarket/orders/internal/repository"
	"vyshmarket/orders/internal/service"
)

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}

func main() {
	port := getEnv("PORT", "8080")
	databaseURL := getEnv("DATABASE_URL", "postgres://orders:orders@localhost:5432/orders")
	kafkaAddress := getEnv("KAFKA_ADDRESS", "localhost:9092")

	// SIGTERM от docker compose stop отменяет ctx: фоновые процессы останавливаются,
	// consumer выходит из группы Kafka.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	repo, err := repository.New(ctx, databaseURL)
	if err != nil {
		log.Fatal(err)
	}

	orders := service.NewOrders(repo)
	results := service.NewResults(repo)
	relay := service.NewRelay(repo, broker.NewPublisher(kafkaAddress, model.TopicPaymentRequests))

	go relay.Run(ctx)

	mux := http.NewServeMux()
	handler.New(orders).Register(mux)

	log.Printf("orders слушает порт %s", port)
	go func() { log.Fatal(http.ListenAndServe(":"+port, mux)) }()

	// Consume работает до SIGTERM, затем выходит из группы Kafka.
	broker.Consume(ctx, kafkaAddress, model.TopicPaymentResults, "orders", results.Receive)
	log.Printf("orders остановлен")
}
