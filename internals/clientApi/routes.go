package clientapi

import (
	"PaySa/internals/clientApi/handler"
	"net/http"
)

func RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /health", handler.Health)
	mux.HandleFunc("POST /pay", handler.CreatePayment)
}
