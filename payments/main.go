// Payments Service: счета пользователей и оплата заказов.
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"vyshmarket/payments/internal/broker"
	"vyshmarket/payments/internal/handler"
	"vyshmarket/payments/internal/model"
	"vyshmarket/payments/internal/repository"
	"vyshmarket/payments/internal/service"
)

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}

func main() {
	port := getEnv("PORT", "8080")
	databaseURL := getEnv("DATABASE_URL", "postgres://payments:payments@localhost:5432/payments")
	kafkaAddress := getEnv("KAFKA_ADDRESS", "localhost:9092")

	// SIGTERM от docker compose stop отменяет ctx: фоновые процессы останавливаются,
	// consumer выходит из группы Kafka.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	repo, err := repository.New(ctx, databaseURL)
	if err != nil {
		log.Fatal(err)
	}

	accounts := service.NewAccounts(repo)
	payments := service.NewPayments(repo)
	relay := service.NewRelay(repo, broker.NewPublisher(kafkaAddress, model.TopicPaymentResults))

	go payments.ProcessInbox(ctx)
	go relay.Run(ctx)

	mux := http.NewServeMux()
	handler.New(accounts).Register(mux)

	log.Printf("payments слушает порт %s", port)
	go func() { log.Fatal(http.ListenAndServe(":"+port, mux)) }()

	// Consume работает до SIGTERM, затем выходит из группы Kafka.
	broker.Consume(ctx, kafkaAddress, model.TopicPaymentRequests, "payments", payments.Receive)
	log.Printf("payments остановлен")
}
