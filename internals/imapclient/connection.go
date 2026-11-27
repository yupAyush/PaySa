package imapclient

import (
	"PaySa/internals/config"
	"sort"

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

func (c *Client) checkNew(ctx context.Context, cl *imapclient.Client, out chan<- RawEmail) error {
	if err := cl.Noop().Wait(); err != nil { // noop here is no operation just to refresh the mails
		return err
	}

	var newer imap.UIDSet
	newer.AddRange(imap.UID(c.lastUID+1), 0) // from lastuid+1 to all of the above

	found, err := cl.UIDSearch(
		&imap.SearchCriteria{
			UID: []imap.UIDSet{newer},
			Header: []imap.SearchCriteriaHeaderField{
				{
					Key:   "From",
					Value: c.cfg.Sender,
				},
			},
		},
		nil,
	).Wait()

	if err != nil {
		return err
	}

	var uids []imap.UID
	for _, uid := range found.AllUIDs() {
		if uint32(uid) > c.lastUID {
			uids = append(uids, uid)
		}
	}

	if len(uids) == 0 {
		return nil
	}

	var set imap.UIDSet
	set.AddNum(uids...)
	body := &imap.FetchItemBodySection{
		Peek: true,
	}

	msgs, err := cl.Fetch(
		set, &imap.FetchOptions{
			UID: true,
			BodySection: []*imap.FetchItemBodySection{

				body,
			},
		},
	).Collect() // fetching whole email content

	if err != nil {
		return err
	}

	// sorting emails

	sort.Slice(msgs, func(i, j int) bool {
		return msgs[i].UID < msgs[j].UID

	})

	for _, m := range msgs {
		email := RawEmail{
			UID:  uint32(m.UID),
			Body: m.FindBodySection(body),
		}

		select {
		case out <- email:
		case <-ctx.Done():
			return ctx.Err()
		}

		if email.UID > c.lastUID {
			if err := c.setLastUID(email.UID); err != nil {
				return err
			}
		}
	}

	return nil

}

func (c *Client) setLastUID(uid uint32) error {
	_, err := c.db.Exec(`
	INSERT INTO imap_state (
	account,
	mailbox,last_uid
	)
	VALUES(?,?,?)
	ON CONFLICT(account,mailbox)
	DO UPDATE SET last_uid=excluded.last_uid


	`, c.cfg.User, c.cfg.MailBox, uid)
	if err != nil {
		return err
	}

	c.lastUID = uid
	c.intialized = true
	return nil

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
