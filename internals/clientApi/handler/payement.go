package handler

import (
	"PaySa/internals/models"
	"encoding/json"
	"net/http"
)

func CreatePayment(w http.ResponseWriter, r *http.Request) {

	var req models.PayementRequest

	decoder := json.NewDecoder(r.Body)

	decoder.DisallowUnknownFields() // blocks unknown fields from json

	err := decoder.Decode(&req)

	if err != nil {
		http.Error(w, "Invalide json", http.StatusBadRequest)

		return
	}

	if req.Amount <= 0 {
		http.Error(w, "Invalid Amount", http.StatusBadRequest)

		return
	}

	w.Header().Set("content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

}
