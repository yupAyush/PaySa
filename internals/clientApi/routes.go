package clientapi

import (
	"PaySa/internals/clientApi/handler"
	"database/sql"
	"net/http"
)

func RegisterRoutes(mux *http.ServeMux, db *sql.DB) {
	mux.HandleFunc("GET /health", handler.Health)
	payments := &handler.PaymentHandler{DB: db}

	mux.HandleFunc("POST /pay", payments.CreatePayment)
}
