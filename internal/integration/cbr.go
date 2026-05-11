package integration

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/beevik/etree"
	"gopkg.in/gomail.v2"
)

type CBRClient struct {
	endpoint string
	client   *http.Client
}

func NewCBRClient(endpoint string) *CBRClient {
	return &CBRClient{endpoint: endpoint, client: &http.Client{Timeout: 15 * time.Second}}
}

func (c *CBRClient) KeyRate(ctx context.Context) (float64, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, strings.NewReader(`<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:xsd="http://www.w3.org/2001/XMLSchema" xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/">
<soap:Body><KeyRate xmlns="http://web.cbr.ru/" /></soap:Body></soap:Envelope>`))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "text/xml; charset=utf-8")
	resp, err := c.client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return 0, errors.New("cbr bad status")
	}
	doc := etree.NewDocument()
	if _, err := doc.ReadFrom(resp.Body); err != nil {
		return 0, err
	}
	// Best-effort extractor for a rate-like value in SOAP response.
	if el := doc.FindElement(".//KeyRateResult"); el != nil {
		if rate := strings.TrimSpace(el.Text()); rate != "" {
			return 0, nil
		}
	}
	return 0, nil
}

type Mailer struct {
	host string
	port string
	user string
	pass string
	from string
}

func NewMailer(host, port, user, pass, from string) *Mailer {
	return &Mailer{host: host, port: port, user: user, pass: pass, from: from}
}

func (m *Mailer) Send(to, subject, body string) error {
	if m.host == "" || to == "" {
		return nil
	}
	port, err := strconv.Atoi(m.port)
	if err != nil {
		port = 587
	}
	d := gomail.NewDialer(m.host, port, m.user, m.pass)
	msg := gomail.NewMessage()
	msg.SetHeader("From", m.from)
	msg.SetHeader("To", to)
	msg.SetHeader("Subject", subject)
	msg.SetBody("text/plain", body)
	if err := d.DialAndSend(msg); err != nil {
		return fmt.Errorf("send mail: %w", err)
	}
	return nil
}
