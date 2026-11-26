package imapclient

import (
	"PaySa/internals/config"

	"context"
	"log"

	"database/sql"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
)

const pollEvery = 10 * time.Second

type RawEmail struct {
	UID  uint32
	Body []byte
}

type Client struct {
	cfg        config.IMAP
	db         *sql.DB
	lastUID    uint32
	intialized bool
}

func New(cfg config.IMAP, db *sql.DB) (*Client, error) {

	_, err := db.Exec(`
	  	CREATE TABLE IF NOT EXISTS imap_state (
		    account TEXT NOT NULL ,
			mailbox TEXT NOT NULL ,
			last_uid INTEGER NOT NULL DEFAULT 0,
			PRIMARY KEY (account,mailbox)
		)

	`)

	if err != nil {
		return nil, err
	}

	c := &Client{
		cfg: cfg,
		db:  db,
	}

	if err := c.readLastUID(); err != nil {
		return nil, err
	}

	return c, nil

}

func (c *Client) Run(ctx context.Context, out chan<- RawEmail) {
	for ctx.Err() == nil {
		err := c.watch(ctx, out)
		if ctx.Err() != nil {
			return
		}
		log.Printf("imap stopped:%v (retrying in %s)", err, pollEvery)
		sleep(ctx, pollEvery)
	}
}

func (c *Client) watch(ctx context.Context, out chan<- RawEmail) error {
	cl, err := imapclient.DialTLS(c.cfg.Addr, nil)
	if err != nil {
		return err
	}
	defer cl.Close()

	if err := cl.Login(c.cfg.User, c.cfg.Pass).Wait(); err != nil {
		return err
	}

	box, err := cl.Select(
		c.cfg.MailBox, &imap.SelectOptions{
			ReadOnly: true,
		},
	).Wait()

	if err != nil {
		return err

	}

	if !c.intialized {
		var uid uint32
		if box.UIDNext > 0 {
			uid = uint32(box.UIDNext) - 1
		}
		if err := c.setLastUID(uid); err != nil {
			return err
		}
	}

	for ctx.Err() == nil {
		if err := c.checkNew(ctx, cl, out); err != nil {
			return err
		}
		if !sleep(ctx, pollEvery) {
			return nil
		}
	}

	return ctx.Err()

}

func (c *Client) readLastUID() error {
	var uid uint32
	err := c.db.QueryRow(`
	  SELECT last_uid 
	  FROM imap_state
	  WHERE account=? AND mailbox=?
	`,
		c.cfg.User,
		c.cfg.MailBox,
	).Scan(&uid)

	if err == sql.ErrNoRows {
		c.lastUID = 0
		c.intialized = false
		return nil
	}
	if err != nil {
		return err
	}
	c.lastUID = uid
	c.intialized = true
	return nil

}

func sleep(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-timer.C:
		return true
	case <-ctx.Done():
		return false

	}
}
