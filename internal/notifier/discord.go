package notifier

import (
	"context"
	"fmt"
	"net/http"

	"github.com/katou/vigilite/internal/monitor"
)

type discordSender struct {
	client     *http.Client
	webhookURL string
}

type discordPayload struct {
	Username string         `json:"username,omitempty"`
	Embeds   []discordEmbed `json:"embeds"`
}

type discordEmbed struct {
	Title       string         `json:"title"`
	Description string         `json:"description"`
	Color       int            `json:"color"`
	Fields      []discordField `json:"fields"`
	Footer      discordFooter  `json:"footer"`
	Timestamp   string         `json:"timestamp"`
}

type discordField struct {
	Name   string `json:"name"`
	Value  string `json:"value"`
	Inline bool   `json:"inline"`
}

type discordFooter struct {
	Text string `json:"text"`
}

func (s *discordSender) Send(ctx context.Context, alerts []monitor.Alert, snapshot monitor.Snapshot) error {
	fields := []discordField{
		{Name: "CPU", Value: fmt.Sprintf("%.1f%%", snapshot.CPUPercent), Inline: true},
		{Name: "Memory", Value: fmt.Sprintf("%.1f%%", snapshot.MemoryPercent), Inline: true},
		{Name: "Disk " + snapshot.DiskMountPoint, Value: fmt.Sprintf("%.1f%%", snapshot.DiskPercent), Inline: true},
	}

	for _, alert := range alerts {
		fields = append(fields, discordField{
			Name:   alert.Title,
			Value:  fmt.Sprintf("%s\nvalue: %s / threshold: %s", alert.Description, alert.Value, alert.Threshold),
			Inline: false,
		})
	}

	payload := discordPayload{
		Username: "Vigilite",
		Embeds: []discordEmbed{
			{
				Title:       "Vigilite Alert",
				Description: fmt.Sprintf("%d alert(s) detected.", len(alerts)),
				Color:       0xD64545,
				Fields:      fields,
				Footer:      discordFooter{Text: "lightweight VPS monitor"},
				Timestamp:   snapshot.CheckedAt.Format("2006-01-02T15:04:05Z07:00"),
			},
		},
	}

	return postJSON(ctx, s.client, s.webhookURL, payload)
}
