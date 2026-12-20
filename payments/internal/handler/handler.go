// Package handler — HTTP-слой Payments.
package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"vyshmarket/payments/internal/model"
	"vyshmarket/payments/internal/service"
)

type Handler struct {
	accounts *service.Accounts
}

func New(accounts *service.Accounts) *Handler {
	return &Handler{accounts: accounts}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /user/{user_id}/account", h.createAccount)
	mux.HandleFunc("GET /user/{user_id}/account", h.getAccount)
	mux.HandleFunc("POST /user/{user_id}/account/add", h.addMoney)
}

type accountResponse struct {
	UserID  string `json:"user_id"`
	Balance string `json:"balance"`
}

type addRequest struct {
	Amount string `json:"amount"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func (h *Handler) createAccount(w http.ResponseWriter, r *http.Request) {
	account, err := h.accounts.Create(r.Context(), r.PathValue("user_id"))
	if err != nil {
		handleError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, toResponse(account))
}

func (h *Handler) getAccount(w http.ResponseWriter, r *http.Request) {
	account, err := h.accounts.Get(r.Context(), r.PathValue("user_id"))
	if err != nil {
		handleError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, toResponse(account))
}

func (h *Handler) addMoney(w http.ResponseWriter, r *http.Request) {
	var request addRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, `Тело запроса должно быть JSON с полем amount — строкой, например {"amount": "100.50"}`)
		return
	}

	account, err := h.accounts.Add(r.Context(), r.PathValue("user_id"), request.Amount)
	if err != nil {
		handleError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, toResponse(account))
}

func toResponse(account model.Account) accountResponse {
	return accountResponse{UserID: account.UserID, Balance: account.Balance.StringFixed(2)}
}

// handleError переводит ошибки сервиса в HTTP-ответы.
func handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, model.ErrInvalidAmount):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, model.ErrAccountNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, model.ErrAccountExists):
		writeError(w, http.StatusConflict, err.Error())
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
