// Package handler — HTTP-слой Orders.
package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"vyshmarket/orders/internal/model"
	"vyshmarket/orders/internal/service"
)

type Handler struct {
	orders *service.Orders
}

func New(orders *service.Orders) *Handler {
	return &Handler{orders: orders}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /user/{user_id}/orders", h.createOrder)
	mux.HandleFunc("GET /user/{user_id}/orders", h.listOrders)
	mux.HandleFunc("GET /user/{user_id}/orders/{id}", h.getOrder)
}

type createRequest struct {
	Amount      string  `json:"amount"`
	Description *string `json:"description"`
}

type orderResponse struct {
	ID          int64        `json:"id"`
	UserID      string       `json:"user_id"`
	Amount      string       `json:"amount"`
	Description string       `json:"description"`
	Status      model.Status `json:"status"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func (h *Handler) createOrder(w http.ResponseWriter, r *http.Request) {
	var request createRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, `Тело запроса должно быть JSON с полями amount (строка) и description, например {"amount": "99.90", "description": "Кружка"}`)
		return
	}

	if request.Description == nil {
		handleError(w, model.ErrMissingDescription)
		return
	}

	order, err := h.orders.Create(r.Context(), r.PathValue("user_id"), request.Amount, *request.Description)
	if err != nil {
		handleError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, toResponse(order))
}

func (h *Handler) listOrders(w http.ResponseWriter, r *http.Request) {
	orders, err := h.orders.List(r.Context(), r.PathValue("user_id"))
	if err != nil {
		handleError(w, err)
		return
	}

	response := make([]orderResponse, len(orders))
	for i, order := range orders {
		response[i] = toResponse(order)
	}

	writeJSON(w, http.StatusOK, response)
}

func (h *Handler) getOrder(w http.ResponseWriter, r *http.Request) {
	order, err := h.orders.Get(r.Context(), r.PathValue("user_id"), r.PathValue("id"))
	if err != nil {
		handleError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, toResponse(order))
}

func toResponse(order model.Order) orderResponse {
	return orderResponse{
		ID:          order.ID,
		UserID:      order.UserID,
		Amount:      order.Amount.StringFixed(2),
		Description: order.Description,
		Status:      order.Status,
	}
}

// handleError переводит ошибки сервиса в HTTP-ответы.
func handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, model.ErrInvalidAmount), errors.Is(err, model.ErrInvalidOrderID), errors.Is(err, model.ErrMissingDescription):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, model.ErrOrderNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	default:
		log.Printf("внутренняя ошибка: %v", err)
		writeError(w, http.StatusInternalServerError, "внутренняя ошибка сервиса")
	}
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, errorResponse{Error: message})
}
