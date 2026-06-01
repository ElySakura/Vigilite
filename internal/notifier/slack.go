package notifier

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/katou/vigilite/internal/monitor"
)

type slackSender struct {
	client     *http.Client
	webhookURL string
}

type slackPayload struct {
	Text        string            `json:"text"`
	Attachments []slackAttachment `json:"attachments"`
}

type slackAttachment struct {
	Color  string       `json:"color"`
	Title  string       `json:"title"`
	Text   string       `json:"text"`
	Fields []slackField `json:"fields"`
}

type slackField struct {
	Title string `json:"title"`
	Value string `json:"value"`
	Short bool   `json:"short"`
}

func (s *slackSender) Send(ctx context.Context, alerts []monitor.Alert, snapshot monitor.Snapshot) error {
	lines := make([]string, 0, len(alerts))
	for _, alert := range alerts {
		lines = append(lines, fmt.Sprintf("*%s*: %s (value: %s / threshold: %s)",
			alert.Title, alert.Description, alert.Value, alert.Threshold))
	}

	payload := slackPayload{
		Text: fmt.Sprintf("Vigilite Alert: %d alert(s) detected.", len(alerts)),
		Attachments: []slackAttachment{
			{
				Color: "#D64545",
				Title: "Vigilite Alert",
				Text:  strings.Join(lines, "\n"),
				Fields: []slackField{
					{Title: "CPU", Value: fmt.Sprintf("%.1f%%", snapshot.CPUPercent), Short: true},
					{Title: "Memory", Value: fmt.Sprintf("%.1f%%", snapshot.MemoryPercent), Short: true},
					{Title: "Disk " + snapshot.DiskMountPoint, Value: fmt.Sprintf("%.1f%%", snapshot.DiskPercent), Short: true},
				},
			},
		},
	}

	return postJSON(ctx, s.client, s.webhookURL, payload)
}
