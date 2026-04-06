// Package config handles loading and validating YAML configuration.
package config

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/chensu1234/portbeat/internal/model"
)

// Config represents the top-level portbeat configuration.
type Config struct {
	CheckInterval  time.Duration    `yaml:"check_interval"`  // Global default check interval
	Timeout        time.Duration    `yaml:"timeout"`        // Global default timeout
	Workers        int              `yaml:"workers"`        // Number of concurrent scanner workers
	LogLevel       string           `yaml:"log_level"`      // Log level: debug, info, warn, error
	LogFile        string           `yaml:"log_file"`       // Log file path
	StateFile      string           `yaml:"state_file"`     // State file path
	Targets        []model.Target   `yaml:"targets"`        // List of targets to monitor
	Notifications  NotificationsCfg `yaml:"notifications"` // Notification channel settings
	Web            WebCfg           `yaml:"web"`            // Web API settings
	Metrics        MetricsCfg       `yaml:"metrics"`        // Prometheus metrics settings
}

// NotificationsCfg holds notification channel configuration.
type NotificationsCfg struct {
	Cooldown time.Duration `yaml:"cooldown"` // Minimum time between alerts per target
	Slack    SlackCfg       `yaml:"slack"`
	Discord  DiscordCfg     `yaml:"discord"`
	Webhook  WebhookCfg     `yaml:"webhook"`
}

// SlackCfg holds Slack webhook settings.
type SlackCfg struct {
	Enabled   bool   `yaml:"enabled"`
	WebhookURL string `yaml:"webhook_url"`
	Channel   string `yaml:"channel"`
	Username  string `yaml:"username"`
}

// DiscordCfg holds Discord webhook settings.
type DiscordCfg struct {
	Enabled   bool   `yaml:"enabled"`
	WebhookURL string `yaml:"webhook_url"`
	Username  string `yaml:"username"`
}

// WebhookCfg holds generic webhook settings.
type WebhookCfg struct {
	Enabled bool              `yaml:"enabled"`
	URL     string            `yaml:"url"`
	Headers map[string]string `yaml:"headers"`
}

// WebCfg holds the HTTP API server settings.
type WebCfg struct {
	Enabled    bool   `yaml:"enabled"`
	Port       int    `yaml:"port"`
	StatusPath string `yaml:"status_path"`
}

// MetricsCfg holds Prometheus metrics settings.
type MetricsCfg struct {
	Enabled bool   `yaml:"enabled"`
	Port    int    `yaml:"port"`
	Path    string `yaml:"path"`
}

// Defaults applies sensible defaults to the configuration.
func (c *Config) Defaults() {
	if c.CheckInterval == 0 {
		c.CheckInterval = 30 * time.Second
	}
	if c.Timeout == 0 {
		c.Timeout = 5 * time.Second
	}
	if c.Workers == 0 {
		c.Workers = 10
	}
	if c.LogLevel == "" {
		c.LogLevel = "info"
	}
	if c.LogFile == "" {
		c.LogFile = "log/portbeat.log"
	}
	if c.StateFile == "" {
		c.StateFile = "var/portbeat.state.json"
	}
	if c.Web.Port == 0 {
		c.Web.Port = 9090
	}
	if c.Web.StatusPath == "" {
		c.Web.StatusPath = "/status"
	}
	if c.Metrics.Path == "" {
		c.Metrics.Path = "/metrics"
	}
	if c.Notifications.Cooldown == 0 {
		c.Notifications.Cooldown = 5 * time.Minute
	}

	// Set defaults on each target
	for i := range c.Targets {
		if c.Targets[i].Protocol == "" {
			c.Targets[i].Protocol = "tcp"
		}
		if c.Targets[i].Enabled {
			// default true, already set
		}
	}
}

// Validate checks the configuration for errors.
func (c *Config) Validate() error {
	if len(c.Targets) == 0 {
		return fmt.Errorf("no targets configured")
	}

	seen := make(map[string]bool)
	for i, t := range c.Targets {
		if t.Name == "" {
			return fmt.Errorf("target %d: name is required", i)
		}
		if seen[t.Name] {
			return fmt.Errorf("target %q: duplicate name", t.Name)
		}
		seen[t.Name] = true

		if t.Host == "" {
			return fmt.Errorf("target %q: host is required", t.Name)
		}
		if t.Port <= 0 || t.Port > 65535 {
			return fmt.Errorf("target %q: port must be between 1 and 65535", t.Name)
		}
		if t.Protocol != "tcp" && t.Protocol != "udp" {
			return fmt.Errorf("target %q: protocol must be 'tcp' or 'udp'", t.Name)
		}
	}

	if c.Web.Port <= 0 || c.Web.Port > 65535 {
		return fmt.Errorf("web.port must be between 1 and 65535")
	}
	if c.Metrics.Path == "" {
		return fmt.Errorf("metrics.path is required when metrics are enabled")
	}

	return nil
}

// Load reads and parses a YAML configuration file.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file %q: %w", path, err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	cfg.Defaults()
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return &cfg, nil
}
