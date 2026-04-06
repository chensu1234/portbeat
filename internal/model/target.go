// Package model defines the core data structures used throughout portbeat.
package model

import (
	"time"
)

// Target represents a service endpoint to monitor.
type Target struct {
	Name      string        `yaml:"name"`      // Unique identifier
	Host      string        `yaml:"host"`      // Hostname or IP address
	Port      int           `yaml:"port"`      // Port number
	Protocol  string        `yaml:"protocol"`  // "tcp" (default) or "udp"
	Enabled   bool          `yaml:"enabled"`   // Whether this target is active
	Interval  time.Duration `yaml:"interval"`  // Per-target check interval (0 = use global)
	Timeout   time.Duration `yaml:"timeout"`   // Per-target timeout (0 = use global)
}

// TargetState represents the current monitoring state of a target.
type TargetState struct {
	Name                 string     `json:"name"`                  // Target name
	Host                 string     `json:"host"`                  // Host
	Port                 int        `json:"port"`                  // Port
	Protocol             string     `json:"protocol"`               // tcp or udp
	Status               string     `json:"status"`                // "up", "down", "unknown"
	LatencyMs            float64    `json:"latency_ms"`             // Round-trip time in milliseconds
	LastCheck            *time.Time `json:"last_check"`            // Timestamp of last check
	LastUp               *time.Time `json:"last_up,omitempty"`     // Timestamp of last successful check
	LastDown             *time.Time `json:"last_down,omitempty"`   // Timestamp of last failed check
	ConsecutiveFailures  int        `json:"consecutive_failures"`  // Consecutive failure count
	Error                string     `json:"error,omitempty"`       // Last error message
}

// StateFile represents the on-disk state file format.
type StateFile struct {
	Version   int           `json:"version"`   // State format version
	UpdatedAt time.Time     `json:"updated_at"` // Last update timestamp
	Targets   []TargetState `json:"targets"`   // Per-target state
}

// Alert represents an alert event to be sent to notification channels.
type Alert struct {
	Type      AlertType `json:"type"`      // down | recovered
	Name      string    `json:"name"`      // Target name
	Host      string    `json:"host"`      // Target host
	Port      int      `json:"port"`      // Target port
	Protocol  string    `json:"protocol"` // tcp or udp
	Message   string    `json:"message"`  // Human-readable alert message
	Details   string    `json:"details"`  // Error details if any
	Timestamp time.Time `json:"timestamp"` // Alert timestamp
}

// AlertType represents the type of alert.
type AlertType string

const (
	AlertDown       AlertType = "down"       // Target went down
	AlertRecovered  AlertType = "recovered" // Target recovered
)

// String implements fmt.Stringer for AlertType.
func (a AlertType) String() string { return string(a) }
