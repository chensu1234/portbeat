// Package notifier sends alert notifications through various channels.
package notifier

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/chensu1234/portbeat/internal/config"
	"github.com/chensu1234/portbeat/internal/model"
)

// Notifier dispatches alerts to configured notification channels.
type Notifier struct {
	cfg      config.NotificationsCfg
	cooldown map[string]time.Time // last alert time per target
	mu       sync.RWMutex
	client   *http.Client
}

// New creates a new Notifier with the given configuration.
func New(cfg config.NotificationsCfg) *Notifier {
	return &Notifier{
		cfg:      cfg,
		cooldown: make(map[string]time.Time),
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// Notify sends an alert if the cooldown period has passed for this target.
func (n *Notifier) Notify(alert model.Alert) bool {
	n.mu.Lock()
	defer n.mu.Unlock()

	// Check cooldown
	if last, ok := n.cooldown[alert.Name]; ok {
		if time.Since(last) < n.cfg.Cooldown {
			return false // Still in cooldown
		}
	}

	n.cooldown[alert.Name] = time.Now()

	// Dispatch to all enabled channels in parallel
	var wg sync.WaitGroup
	if n.cfg.Slack.Enabled {
		wg.Add(1)
		go func() { defer wg.Done(); n.sendSlack(alert) }()
	}
	if n.cfg.Discord.Enabled {
		wg.Add(1)
		go func() { defer wg.Done(); n.sendDiscord(alert) }()
	}
	if n.cfg.Webhook.Enabled {
		wg.Add(1)
		go func() { defer wg.Done(); n.sendWebhook(alert) }()
	}
	wg.Wait()

	return true
}

// InCooldown returns true if the given target is still in its cooldown period.
func (n *Notifier) InCooldown(targetName string) bool {
	n.mu.RLock()
	defer n.mu.RUnlock()
	if last, ok := n.cooldown[targetName]; ok {
		return time.Since(last) < n.cfg.Cooldown
	}
	return false
}

// --- Slack ---

// slackMessage formats alerts for Slack's webhook API.
type slackMessage struct {
	Channel   string            `json:"channel,omitempty"`
	Username  string            `json:"username,omitempty"`
	Text      string            `json:"text,omitempty"`
	Attachments []slackAttachment `json:"attachments,omitempty"`
}

type slackAttachment struct {
	Color  string        `json:"color"`
	Title  string        `json:"title"`
	Text   string        `json:"text"`
	Fields []slackField  `json:"fields,omitempty"`
	Footer string        `json:"footer,omitempty"`
}

type slackField struct {
	Title string `json:"title"`
	Value string `json:"value"`
	Short bool   `json:"short"`
}

func (n *Notifier) sendSlack(alert model.Alert) {
	color := "#2ecc71" // green — recovered
	icon := "✅"
	if alert.Type == model.AlertDown {
		color = "#e74c3c" // red — down
		icon = "🚨"
	}

	title := fmt.Sprintf("%s Service %s: %s", icon, alert.Type, alert.Name)
	text := alert.Message
	if alert.Details != "" {
		text += "\n" + alert.Details
	}

	attachment := slackAttachment{
		Color: color,
		Title: title,
		Text:  text,
		Fields: []slackField{
			{Title: "Host", Value: fmt.Sprintf("%s:%d", alert.Host, alert.Port), Short: true},
			{Title: "Protocol", Value: alert.Protocol, Short: true},
			{Title: "Time", Value: alert.Timestamp.Format(time.RFC1123), Short: false},
		},
		Footer: "portbeat",
	}

	msg := slackMessage{
		Username:    n.cfg.Slack.Username,
		Channel:     n.cfg.Slack.Channel,
		Attachments: []slackAttachment{attachment},
	}

	body, _ := json.Marshal(msg)
	resp, err := n.client.Post(
		n.cfg.Slack.WebhookURL,
		"application/json",
		bytes.NewReader(body),
	)
	if err != nil {
		// Silently log — don't fail the check
		return
	}
	defer resp.Body.Close()
}

// --- Discord ---

// discordMessage formats alerts for Discord's webhook API.
type discordMessage struct {
	Username string          `json:"username,omitempty"`
	Content  string          `json:"content,omitempty"`
	Embeds   []discordEmbed  `json:"embeds,omitempty"`
}

type discordEmbed struct {
	Color       int           `json:"color"`
	Title       string        `json:"title"`
	Description string        `json:"description"`
	Fields      []discordField `json:"fields,omitempty"`
	Footer      discordFooter  `json:"footer,omitempty"`
}

type discordField struct {
	Name   string `json:"name"`
	Value  string `json:"value"`
	Inline bool   `json:"inline"`
}

type discordFooter struct {
	Text string `json:"text"`
}

func (n *Notifier) sendDiscord(alert model.Alert) {
	color := 3066993 // green — recovered
	icon := "✅"
	if alert.Type == model.AlertDown {
		color = 15158332 // red — down
		icon = "🚨"
	}

	title := fmt.Sprintf("%s Service %s: %s", icon, alert.Type, alert.Name)
	desc := alert.Message
	if alert.Details != "" {
		desc += "\n" + alert.Details
	}

	embed := discordEmbed{
		Color:       color,
		Title:       title,
		Description: desc,
		Fields: []discordField{
			{Name: "Host", Value: fmt.Sprintf("%s:%d", alert.Host, alert.Port), Inline: true},
			{Name: "Protocol", Value: alert.Protocol, Inline: true},
			{Name: "Time", Value: alert.Timestamp.Format(time.RFC1123), Inline: false},
		},
		Footer: discordFooter{Text: "portbeat"},
	}

	msg := discordMessage{
		Username: n.cfg.Discord.Username,
		Embeds:   []discordEmbed{embed},
	}

	body, _ := json.Marshal(msg)
	resp, err := n.client.Post(
		n.cfg.Discord.WebhookURL,
		"application/json",
		bytes.NewReader(body),
	)
	if err != nil {
		return
	}
	defer resp.Body.Close()
}

// --- Generic Webhook ---

func (n *Notifier) sendWebhook(alert model.Alert) {
	body, err := json.Marshal(alert)
	if err != nil {
		return
	}

	req, err := http.NewRequest("POST", n.cfg.Webhook.URL, bytes.NewReader(body))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range n.cfg.Webhook.Headers {
		req.Header.Set(k, v)
	}

	resp, err := n.client.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()
}
