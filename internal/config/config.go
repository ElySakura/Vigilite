package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const defaultConfigFile = "config.json"

type Config struct {
	CheckIntervalSeconds int            `json:"check_interval_seconds"`
	DiscordWebhookURL    string         `json:"discord_webhook_url,omitempty"`
	CooldownMinutes      int            `json:"cooldown_minutes"`
	DiskMountPoint       string         `json:"disk_mount_point,omitempty"`
	Thresholds           Thresholds     `json:"thresholds"`
	MonitorProcesses     []string       `json:"monitor_processes"`
	Notifier             NotifierConfig `json:"notifier"`
}

type Thresholds struct {
	CPUPercent    float64 `json:"cpu_percent"`
	MemoryPercent float64 `json:"memory_percent"`
	DiskPercent   float64 `json:"disk_percent"`
}

type NotifierConfig struct {
	Type       string `json:"type"`
	WebhookURL string `json:"webhook_url"`
}

func Load(path string) (*Config, error) {
	if path == "" {
		exe, err := os.Executable()
		if err != nil {
			return nil, fmt.Errorf("resolve executable path: %w", err)
		}
		path = filepath.Join(filepath.Dir(exe), defaultConfigFile)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	cfg.applyDefaults()
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func (c *Config) applyDefaults() {
	if c.CheckIntervalSeconds == 0 {
		c.CheckIntervalSeconds = 60
	}
	if c.CooldownMinutes == 0 {
		c.CooldownMinutes = 15
	}
	if c.DiskMountPoint == "" {
		c.DiskMountPoint = "/"
	}
	if c.Thresholds.CPUPercent == 0 {
		c.Thresholds.CPUPercent = 90
	}
	if c.Thresholds.MemoryPercent == 0 {
		c.Thresholds.MemoryPercent = 85
	}
	if c.Thresholds.DiskPercent == 0 {
		c.Thresholds.DiskPercent = 90
	}

	c.Notifier.Type = strings.ToLower(strings.TrimSpace(c.Notifier.Type))
	c.Notifier.WebhookURL = strings.TrimSpace(c.Notifier.WebhookURL)
	c.DiscordWebhookURL = strings.TrimSpace(c.DiscordWebhookURL)

	if c.Notifier.WebhookURL == "" && c.DiscordWebhookURL != "" {
		c.Notifier.Type = "discord"
		c.Notifier.WebhookURL = c.DiscordWebhookURL
	}
	if c.Notifier.Type == "" && c.Notifier.WebhookURL != "" {
		c.Notifier.Type = "discord"
	}
}

func (c Config) Validate() error {
	if c.CheckIntervalSeconds <= 0 {
		return errors.New("check_interval_seconds must be greater than 0")
	}
	if c.CooldownMinutes < 0 {
		return errors.New("cooldown_minutes must be 0 or greater")
	}
	if c.DiskMountPoint == "" {
		return errors.New("disk_mount_point is required")
	}
	if err := validatePercent("thresholds.cpu_percent", c.Thresholds.CPUPercent); err != nil {
		return err
	}
	if err := validatePercent("thresholds.memory_percent", c.Thresholds.MemoryPercent); err != nil {
		return err
	}
	if err := validatePercent("thresholds.disk_percent", c.Thresholds.DiskPercent); err != nil {
		return err
	}
	if c.Notifier.WebhookURL == "" {
		return errors.New("notifier.webhook_url is required")
	}
	switch c.Notifier.Type {
	case "discord", "slack":
		return nil
	default:
		return fmt.Errorf("notifier.type must be one of: discord, slack")
	}
}

func validatePercent(name string, value float64) error {
	if value <= 0 || value > 100 {
		return fmt.Errorf("%s must be greater than 0 and less than or equal to 100", name)
	}
	return nil
}
