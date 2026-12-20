// API Gateway: единая точка входа ВышМаркета, только маршрутизация.
package main

import (
	"log"
	"net/http"
	"net/url"
	"os"

	"vyshmarket/gateway/internal/handler"
)

func main() {
	port := getEnv("PORT", "8080")
	paymentsURL := mustParse(getEnv("PAYMENTS_URL", "http://payments:8080"))
	ordersURL := mustParse(getEnv("ORDERS_URL", "http://orders:8080"))

	mux := http.NewServeMux()
	handler.New(paymentsURL, ordersURL).Register(mux)

	log.Printf("gateway слушает порт %s, Swagger: http://localhost:%s/swagger/", port, port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}

func mustParse(raw string) *url.URL {
	parsed, err := url.Parse(raw)
	if err != nil {
		log.Fatalf("некорректный адрес %q: %v", raw, err)
	}

	return parsed
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}
