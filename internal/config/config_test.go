package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadSupportsLegacyDiscordWebhookURL(t *testing.T) {
	path := writeConfig(t, `{
		"discord_webhook_url": "https://discord.com/api/webhooks/example",
		"monitor_processes": ["java"]
	}`)

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	if cfg.Notifier.Type != "discord" {
		t.Fatalf("Notifier.Type = %q, want discord", cfg.Notifier.Type)
	}
	if cfg.Notifier.WebhookURL != "https://discord.com/api/webhooks/example" {
		t.Fatalf("Notifier.WebhookURL = %q", cfg.Notifier.WebhookURL)
	}
	if cfg.CheckIntervalSeconds != 60 {
		t.Fatalf("CheckIntervalSeconds = %d, want 60", cfg.CheckIntervalSeconds)
	}
	if cfg.DiskMountPoint != "/" {
		t.Fatalf("DiskMountPoint = %q, want /", cfg.DiskMountPoint)
	}
}

func TestLoadSupportsSlackNotifier(t *testing.T) {
	path := writeConfig(t, `{
		"check_interval_seconds": 30,
		"cooldown_minutes": 5,
		"disk_mount_point": "/var",
		"thresholds": {
			"cpu_percent": 75,
			"memory_percent": 80,
			"disk_percent": 85
		},
		"notifier": {
			"type": "slack",
			"webhook_url": "https://hooks.slack.com/services/example"
		}
	}`)

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}

	if cfg.Notifier.Type != "slack" {
		t.Fatalf("Notifier.Type = %q, want slack", cfg.Notifier.Type)
	}
	if cfg.DiskMountPoint != "/var" {
		t.Fatalf("DiskMountPoint = %q, want /var", cfg.DiskMountPoint)
	}
}

func writeConfig(t *testing.T, body string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	return path
}
