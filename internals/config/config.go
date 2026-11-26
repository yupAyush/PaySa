package config

import (
	"errors"
	"os"
)

type IMAP struct {
	Addr      string
	User      string
	Pass      string
	MailBox   string
	Sender    string // alert@whateverbank.como
	Statefile string
}

func Load() (IMAP, error) {
	c := IMAP{
		Addr:      env("IMAP_ADDR", "imap.gmail.com:993"),
		User:      os.Getenv("IMAP_USER"),
		Pass:      os.Getenv("IMAP_PASS"),
		MailBox:   env("IMAP_MAILBOX", "INBOX"),
		Sender:    os.Getenv("IMAP_SENDER"),
		Statefile: env("STATE_FILE", "state.json"),
	}
	if c.User == "" || c.Pass == "" || c.Sender == "" {
		return c, errors.New("set IMAP_USER ,IMAP_PASS and IMAP_SENDER env vars")
	}
	return c, nil
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}

	return def
}
