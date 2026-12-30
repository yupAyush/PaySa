package banks

import (
	"PaySa/internals/models"
	"errors"
	"strconv"
	"strings"
	"time"
)

//strings.cut() // before, after, found := strings.Cut(s, sep)

type HDFCParser struct{}

func (p HDFCParser) Parse(
	uid uint32,
	body string,
) (*models.Transaction, error) {
	body = strings.Join(strings.Fields(body), " ")

	txn := &models.Transaction{
		UID:         uid,
		Bank:        "HDFC",
		Currency:    "INR",
		PaymentMode: "UPI",
	}

	amount := extractBetween(body, "Rs.", "has been")

	paise, err := toPaise(amount)

	if err != nil {
		return nil, err
	}

	txn.AmountPaise = paise

	description := extractBetween(body, "has been", "account ending in")
	_, afterAccount, _ := strings.Cut(body, "account ending in")
	account, _, _ := strings.Cut(strings.TrimSpace(afterAccount), " ")
	txn.Account = strings.TrimRight(account, ".,")

	switch {
	case strings.Contains(description, "credited"):
		txn.Type = "credit"

	case strings.Contains(description, "debited"):
		txn.Type = "debit"

	default:
		return nil, errors.New("transaction type not found")

	}

	date := extractBetween(body, "Date:", "b.")

	ist := time.FixedZone("IST", 19800)

	txn.Date, err = time.ParseInLocation("02-01-06", date, ist)

	if err != nil {
		return nil, err
	}

	if txn.Type == "credit" {
		txn.Counterparty = extractBetween(body, "Sender:", "(VPA:")

	} else {
		txn.Counterparty = extractBetween(
			body, "Receiver:", "(VPA:",
		)

		if txn.Counterparty == "" {
			txn.Counterparty = extractBetween(
				body, "Recipient:", "(VPA:",
			)
		}
	}

	txn.VPA = extractBetween(body, "(VPA:", ")")

	txn.ReferenceNo = extractBetween(
		body, "UPI Reference No.:", "Need Help",
	)

	if len(txn.Account) != 4 || !isDigits(txn.Account) {
		return nil, errors.New("invalid account number")
	}

	if txn.ReferenceNo == "" || !isDigits(txn.ReferenceNo) {
		return nil, errors.New("invalid UPI reference number")
	}

	return txn, nil

}

func extractBetween(text, start, end string) string {

	_, after, found := strings.Cut(text, start)

	if !found {
		return ""
	}

	value, _, found := strings.Cut(after, end)

	if !found {
		return ""
	}

	return strings.TrimSpace(value)

}

func toPaise(amount string) (int64, error) {
	amount = strings.ReplaceAll(amount, ",", "")

	whole, fraction, _ := strings.Cut(amount, ".")

	if fraction == "" {
		fraction = "00"
	}

	if len(fraction) == 1 {
		fraction += "0"
	}

	if len(fraction) != 2 || !isDigits(fraction) || !isDigits(whole) {
		return 0, errors.New("invalid transaction amount")
	}
	return strconv.ParseInt(whole+fraction, 10, 64)

}

func isDigits(value string) bool {
	if value == "" {
		return false
	}

	for _, ch := range value {
		if ch < '0' || ch > '9' {
			return false
		}
	}

	return true
}
