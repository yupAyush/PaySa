package main

import (
	clientapi "PaySa/internals/clientApi"
	"PaySa/internals/config"
	"PaySa/internals/database"
	"PaySa/internals/imapclient"
	"PaySa/internals/models"
	"PaySa/internals/parser"
	"context"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"github.com/joho/godotenv"
)

func main() {

	go clientapi.Start()

	if err := godotenv.Load(); err != nil {
		log.Printf(".env file not found ; using System environmnet variables")
	}

	cfg, err := config.Load()

	if err != nil {
		log.Fatal("config error", err)
	}

	db, err := database.Open()

	if err != nil {
		log.Printf("Database connection failed: %v", err)
	}

	defer db.Close()

	log.Println("Database connected")

	imapClient, err := imapclient.New(cfg, db)

	if err != nil {
		log.Fatal("IMAP client intialization failed:", err)
	}

	emailParser := parser.New(cfg.Sender)

	emails := make(chan imapclient.RawEmail, 100)

	transaction := make(chan models.Transaction, 100)

	// creating cancellation context

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)

	defer stop()

	var wg sync.WaitGroup

	wg.Add(1)

	go func() {
		defer wg.Done()
		defer close(emails)

		log.Println("starting IMAP client")

		imapClient.Run(ctx, emails)

		log.Println("imap client stopped")

	}()

	wg.Add(1)

	go func() {
		defer wg.Done()
		defer close(transaction)

		log.Println("Starting parser")

		emailParser.Run(ctx, emails, transaction)

		log.Println("email parser stopped")

	}()

	wg.Add(1)

	go func() {
		defer wg.Done()

		for txn := range transaction {
			log.Printf(
				"transaction received : banks=%s amount=%d  type=%s reference =%s date=%s",
				txn.Bank,
				txn.AmountPaise,
				txn.Type,
				txn.ReferenceNo,
				txn.Date,
			)

			// need to do this , will create a func which will check if current transaction matches any
			// matches the request by client
		}

	}()

	log.Printf("PaySa is running")

	<-ctx.Done()

	log.Println("shutdown signal received")

	wg.Wait()

	log.Println("PaySa stopped")

}
