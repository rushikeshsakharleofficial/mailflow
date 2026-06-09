package imap

import (
	"context"
	"fmt"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
)

type Client struct {
	c *imapclient.Client
}

func Dial(host string, port int, useTLS bool) (*Client, error) {
	addr := fmt.Sprintf("%s:%d", host, port)
	var (
		c   *imapclient.Client
		err error
	)
	opts := &imapclient.Options{}
	if useTLS {
		c, err = imapclient.DialTLS(addr, opts)
	} else {
		c, err = imapclient.DialInsecure(addr, opts)
	}
	if err != nil {
		return nil, fmt.Errorf("imap dial %s: %w", addr, err)
	}
	return &Client{c: c}, nil
}

func (cl *Client) Login(username, password string) error {
	return cl.c.Login(username, password).Wait()
}

func (cl *Client) Close() {
	cl.c.Logout()
}

func (cl *Client) ListFolders(_ context.Context) ([]string, error) {
	mailboxes, err := cl.c.List("", "*", nil).Collect()
	if err != nil {
		return nil, err
	}
	folders := make([]string, 0, len(mailboxes))
	for _, m := range mailboxes {
		folders = append(folders, m.Mailbox)
	}
	return folders, nil
}

func (cl *Client) SelectFolder(folder string) error {
	_, err := cl.c.Select(folder, nil).Wait()
	return err
}

type FetchedEmail struct {
	UID         uint32
	MessageID   string
	FromName    string
	FromAddress string
	To          []AddrPair
	CC          []AddrPair
	Subject     string
	BodyText    string
	Flags       []imap.Flag
}

type AddrPair struct {
	Name    string
	Address string
}

func (cl *Client) FetchEmails(_ context.Context, folder string, since uint32) ([]FetchedEmail, error) {
	if err := cl.SelectFolder(folder); err != nil {
		return nil, err
	}

	// Fetch by sequence range: since:* (Stop=0 means * in go-imap v2)
	var seqSet imap.SeqSet
	seqSet.AddRange(since, 0)

	fetchOptions := &imap.FetchOptions{
		Flags:    true,
		Envelope: true,
		BodySection: []*imap.FetchItemBodySection{
			{Specifier: imap.PartSpecifierText},
		},
	}

	msgs, err := cl.c.Fetch(seqSet, fetchOptions).Collect()
	if err != nil {
		return nil, err
	}

	result := make([]FetchedEmail, 0, len(msgs))
	for _, m := range msgs {
		e := FetchedEmail{
			UID:   uint32(m.SeqNum),
			Flags: m.Flags,
		}
		if m.Envelope != nil {
			e.Subject = m.Envelope.Subject
			e.MessageID = m.Envelope.MessageID
			if len(m.Envelope.From) > 0 {
				e.FromName = m.Envelope.From[0].Name
				e.FromAddress = m.Envelope.From[0].Addr()
			}
			for _, a := range m.Envelope.To {
				e.To = append(e.To, AddrPair{Name: a.Name, Address: a.Addr()})
			}
			for _, a := range m.Envelope.Cc {
				e.CC = append(e.CC, AddrPair{Name: a.Name, Address: a.Addr()})
			}
		}
		for _, section := range m.BodySection {
			e.BodyText = string(section)
		}
		result = append(result, e)
	}
	return result, nil
}
