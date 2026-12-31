package models

import "time"

type Transaction struct {
	UID          uint32    `json:"uid"`
	Bank         string    `json:"bank"`
	AmountPaise  int64     `json:"amount_paise"`
	Currency     string    `json:"currency"`
	Type         string    `json:"type"`
	Account      string    `json:"account"`
	Counterparty string    `json:"counterparty"`
	VPA          string    `json:"vpa"` // bascially upi id
	ReferenceNo  string    `json:"reference_no"`
	PaymentMode  string    `json:"payment_mode"`
	Date         time.Time `json:"date"`
}

type PayementRequest struct {
	Amount int64  `json:"amount"`
	Id     string `json:"id"`
}
