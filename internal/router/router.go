package router

import (
	"net/http"

	"github.com/gorilla/mux"

	"bankapi/internal/handler"
	"bankapi/internal/middleware"
)

func New(h *handler.Handler, jwtSecret string) http.Handler {
	r := mux.NewRouter()
	r.HandleFunc("/register", h.Register).Methods(http.MethodPost)
	r.HandleFunc("/login", h.Login).Methods(http.MethodPost)

	s := r.PathPrefix("/").Subrouter()
	s.Use(middleware.Auth(jwtSecret))
	s.HandleFunc("/accounts", h.CreateAccount).Methods(http.MethodPost)
	s.HandleFunc("/accounts", h.ListAccounts).Methods(http.MethodGet)
	s.HandleFunc("/accounts/topup", h.TopUpAccount).Methods(http.MethodPost)
	s.HandleFunc("/cards", h.IssueCard).Methods(http.MethodPost)
	s.HandleFunc("/cards", h.ListCards).Methods(http.MethodGet)
	s.HandleFunc("/transfer", h.Transfer).Methods(http.MethodPost)
	s.HandleFunc("/credits", h.CreateCredit).Methods(http.MethodPost)
	s.HandleFunc("/analytics", h.Analytics).Methods(http.MethodGet)
	s.HandleFunc("/credits/{creditId}/schedule", h.CreditSchedule).Methods(http.MethodGet)
	s.HandleFunc("/accounts/{accountId}/predict", h.PredictBalance).Methods(http.MethodGet)

	return r
}
