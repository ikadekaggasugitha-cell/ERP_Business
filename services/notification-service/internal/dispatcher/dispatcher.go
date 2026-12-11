package dispatcher

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/smtp"
	"net/url"
	"os"
	"strings"
	"time"
)

type SMTPConfig struct {
	Host     string
	Port     string
	Username string
	Password string
	From     string
}

func SMTPConfigFromEnv() SMTPConfig {
	port := strings.TrimSpace(os.Getenv("SMTP_PORT"))
	if port == "" {
		port = "587"
	}
	from := strings.TrimSpace(os.Getenv("SMTP_FROM"))
	if from == "" {
		from = "noreply@erp.sinergibusiness.com"
	}
	return SMTPConfig{
		Host:     strings.TrimSpace(os.Getenv("SMTP_HOST")),
		Port:     port,
		Username: strings.TrimSpace(os.Getenv("SMTP_USERNAME")),
		Password: strings.TrimSpace(os.Getenv("SMTP_PASSWORD")),
		From:     from,
	}
}

// SignWebhookPayload produces "sha256=<hex>" HMAC-SHA256 signature.
func SignWebhookPayload(secret string, payload []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write(payload)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

// VerifyWebhookSignature validates HMAC-SHA256 signatures in constant time.
func VerifyWebhookSignature(secret string, payload []byte, sig string) bool {
	s := strings.TrimSpace(sig)
	if s == "" || secret == "" {
		return false
	}
	if !strings.HasPrefix(strings.ToLower(s), "sha256=") {
		s = "sha256=" + strings.ToLower(s)
	} else {
		s = "sha256=" + strings.ToLower(s[7:])
	}
	expected := SignWebhookPayload(secret, payload)
	return hmac.Equal([]byte(s), []byte(expected))
}

// ValidateTargetURL rejects non-http(s) URLs and metadata/link-local SSRF targets.
func ValidateTargetURL(raw string) error {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return errors.New("targetUrl harus berupa URL http/https yang valid")
	}
	host := strings.ToLower(u.Hostname())
	if host == "169.254.169.254" || host == "metadata.google.internal" || strings.HasPrefix(host, "169.254.") {
		return errors.New("targetUrl mengarah ke host link-local/metadata yang dilarang")
	}
	return nil
}

// NextBackoff computes capped exponential backoff: min(2^attempt * 5s, 1h).
func NextBackoff(attempt int32) time.Duration {
	if attempt < 0 {
		attempt = 0
	}
	if attempt > 10 {
		return time.Hour
	}
	d := (1 << uint(attempt)) * 5 * time.Second
	if d > time.Hour {
		return time.Hour
	}
	return d
}

// DeliverWebhook posts signed JSON webhook payload to an external endpoint.
func DeliverWebhook(ctx context.Context, client *http.Client, targetURL, secret, deliveryID, eventType string, payload []byte) (int, error) {
	if err := ValidateTargetURL(targetURL); err != nil {
		return 0, err
	}
	if client == nil {
		client = &http.Client{Timeout: 5 * time.Second, Transport: http.DefaultTransport}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, targetURL, bytes.NewReader(payload))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-ERP-Signature-256", SignWebhookPayload(secret, payload))
	req.Header.Set("X-ERP-Event", eventType)
	req.Header.Set("X-ERP-Delivery-Id", deliveryID)

	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	_ = resp.Body.Close()
	if resp.StatusCode >= 300 {
		return resp.StatusCode, fmt.Errorf("webhook returned HTTP %d", resp.StatusCode)
	}
	return resp.StatusCode, nil
}

// SendEmail sends SMTP mail when SMTP_HOST is configured, or acts as a safe dry-run in dev.
func SendEmail(cfg SMTPConfig, to, subject, body string) error {
	if strings.TrimSpace(cfg.Host) == "" {
		return nil
	}
	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s\r\n",
		cfg.From, to, subject, body)
	var auth smtp.Auth
	if cfg.Username != "" {
		auth = smtp.PlainAuth("", cfg.Username, cfg.Password, cfg.Host)
	}
	return smtp.SendMail(cfg.Host+":"+cfg.Port, auth, cfg.From, []string{to}, []byte(msg))
}
