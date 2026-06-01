package notifier

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/katou/vigilite/internal/config"
	"github.com/katou/vigilite/internal/monitor"
)

type Sender interface {
	Send(ctx context.Context, alerts []monitor.Alert, snapshot monitor.Snapshot) error
}

func New(cfg config.NotifierConfig) (Sender, error) {
	client := &http.Client{Timeout: 10 * time.Second}

	switch cfg.Type {
	case "discord":
		return &discordSender{client: client, webhookURL: cfg.WebhookURL}, nil
	case "slack":
		return &slackSender{client: client, webhookURL: cfg.WebhookURL}, nil
	default:
		return nil, fmt.Errorf("unsupported notifier type: %s", cfg.Type)
	}
}

func postJSON(ctx context.Context, client *http.Client, url string, payload any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal webhook payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create webhook request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "Vigilite/1.0")

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("send webhook request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("webhook returned %s: %s", resp.Status, string(respBody))
	}

	return nil
}
