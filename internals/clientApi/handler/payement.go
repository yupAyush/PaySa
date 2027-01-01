package handler

import (
	"PaySa/internals/database"
	"PaySa/internals/models"
	"PaySa/internals/utils"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
)

type PaymentHandler struct {
	DB *sql.DB
}

func (h *PaymentHandler) CreatePayment(w http.ResponseWriter, r *http.Request) {

	var req models.PayementRequest

	decoder := json.NewDecoder(r.Body)

	decoder.DisallowUnknownFields() // blocks unknown fields from json

	err := decoder.Decode(&req)

	if err != nil || decoder.Decode(new(any)) != io.EOF {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)

		return
	}

	key := strings.TrimSpace(r.Header.Get("idempotency-key"))

	if key == "" {
		http.Error(w, "Missing Idempotency-Key", http.StatusBadRequest)
	}

	amount, err := utils.ToPaise(req.Amount)
	if err != nil || amount <= 0 {
		http.Error(w, "Invalid amount", http.StatusBadRequest)
		return
	}
	id, err := database.InsertPayment(r.Context(), h.DB, key, amount)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "payment already exists", http.StatusConflict)
		return
	}

	if err != nil || decoder.Decode(new(any)) != io.EOF {
		http.Error(w, "Failed to create payment", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]any{"payment_id": id, "amount_paise": amount, "status": "PENDING"})

}
