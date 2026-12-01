package parser

import (
	"bytes"

	"io"
	"strings"

	"github.com/emersion/go-message/mail"
	"golang.org/x/net/html"
)

type DecodedEmail struct {
	From    string
	Subject string
	Body    string
}

func Decode(raw []byte) (*DecodedEmail, error) {
	reader, err := mail.CreateReader(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}

	defer reader.Close()

	email := &DecodedEmail{}

	email.Subject, _ = reader.Header.Subject()
	addresess, err := reader.Header.AddressList("From")

	if err == nil && len(addresess) > 0 {
		email.From = addresess[0].Address

	}

	var plainText string
	var htmlText string

	for {
		part, err := reader.NextPart()

		if err == io.EOF {
			break
		}

		if err != nil {
			return nil, err
		}

		header, ok := part.Header.(*mail.InlineHeader)

		if !ok {
			continue
		}

		contentType, _, err := header.ContentType()

		if err != nil {
			return nil, err
		}

		content, err := io.ReadAll(part.Body)

		if err != nil {
			return nil, err
		}

		switch contentType {
		case "text/plain":
			plainText += string(content) + "\n"
		case "text/html":
			htmlText += string(content) + "\n"
		}
	}

	if strings.TrimSpace(plainText) != "" {
		email.Body = plainText
	} else {
		email.Body, err = htmlToText(htmlText)
		if err != nil {
			return nil, err
		}
	}

	email.Body = strings.Join(
		strings.Fields(email.Body), " ",
	)

	return email, nil
}

func htmlToText(content string) (string, error) {
	doc, err := html.Parse(strings.NewReader(content))

	if err != nil {
		return "", err
	}

	var result strings.Builder

	var walk func(*html.Node)

	walk = func(node *html.Node) {
		if node.Type == html.ElementNode {
			switch node.Data {
			case "script", "style", "head":
				return
			}
		}

		if node.Type == html.TextNode {
			result.WriteString(node.Data)
			result.WriteString(" ")
		}

		for child := node.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}

	}

	walk(doc)

	return result.String(), nil
}
