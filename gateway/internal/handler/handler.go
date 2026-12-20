// Package handler — маршрутизация Gateway и Swagger, описание API в api/openapi.yaml.
package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"

	httpSwagger "github.com/swaggo/http-swagger/v2"

	"vyshmarket/gateway/api"
)

type Handler struct {
	payments http.Handler
	orders   http.Handler
}

func New(paymentsURL, ordersURL *url.URL) *Handler {
	return &Handler{payments: proxy(paymentsURL), orders: proxy(ordersURL)}
}

// Register направляет запросы по третьему сегменту пути. Путь передаётся без изменений.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.Handle("/user/{user_id}/account", h.payments)
	mux.Handle("/user/{user_id}/account/", h.payments)
	mux.Handle("/user/{user_id}/orders", h.orders)
	mux.Handle("/user/{user_id}/orders/", h.orders)

	// Swagger UI для api/openapi.yaml.
	mux.HandleFunc("GET /openapi.yaml", serveSpec)
	mux.Handle("GET /swagger/", httpSwagger.Handler(httpSwagger.URL("/openapi.yaml")))
}

func proxy(target *url.URL) http.Handler {
	reverseProxy := httputil.NewSingleHostReverseProxy(target)
	reverseProxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusBadGateway)
		json.NewEncoder(w).Encode(map[string]string{"error": "сервис недоступен"})
	}

	return reverseProxy
}

func serveSpec(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
	w.Write(api.Spec)
}
