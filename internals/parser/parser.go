package parser

import (
	"PaySa/internals/imapclient"
	"PaySa/internals/models"
	"PaySa/internals/parser/banks"
	"context"
	"log"
	"strings"
)

type BankParser interface {
	Parse(uid uint32, body string) (*models.Transaction, error)
}

type Parser struct {
	banks map[string]BankParser
}

func New(hdfcsender string) *Parser {
	return &Parser{
		banks: map[string]BankParser{
			strings.ToLower(hdfcsender): banks.HDFCParser{},
		},
	}
}

func (p *Parser) Run(
	ctx context.Context,
	in <-chan imapclient.RawEmail,
	out chan<- models.Transaction,
) {
	for {
		select {
		case <-ctx.Done():
			return
		case raw, ok := <-in:
			if !ok {
				return
			}
			email, err := Decode(raw.Body)

			if err != nil {
				log.Printf("decode failed: %v", err)
				continue
			}

			bankParser, exists := p.banks[strings.ToLower(email.From)]
			if !exists {
				log.Printf("unsupported email sender")
				continue
			}

			txn, err := bankParser.Parse(raw.UID, email.Body)

			if err != nil {
				log.Printf("parse failed %v", err)
				continue
			}

			select {
			case out <- *txn:
			case <-ctx.Done():
				return

			}

		}
	}
}
