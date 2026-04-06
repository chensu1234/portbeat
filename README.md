# portbeat 🖥️

> Lightweight TCP/UDP port monitoring daemon with latency tracking, state persistence, and multi-channel alerting.

[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](https://opensource.org/licenses/MIT)
[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8.svg)](https://golang.org/)
[![Build Status](https://img.shields.io/badge/build-passing-green.svg)](https://github.com/chensu1234/portbeat)
[![Platform](https://img.shields.io/badge/Platform-Linux%20%7C%20macOS-orange.svg)](https://golang.org/)

**portbeat** is a fast, zero-dependency port monitoring agent written in Go. It continuously checks the availability and response latency of TCP and UDP endpoints, persists state across restarts, exposes metrics for Prometheus, and sends alerts through Slack, Discord, or generic webhooks when services go down or recover.

## ✨ Features

- 🔍 **Multi-protocol** — TCP connect scans and UDP ICMP-probe checks
- ⚡ **High performance** — Concurrent worker pool for parallel checks
- 📊 **Latency tracking** — Per-target round-trip time measurement
- 💾 **State persistence** — JSON-based state file survives restarts
- 🔔 **Smart alerting** — Fire only on state transitions (DOWN→UP, UP→DOWN)
- ⏱️ **Rate limiting** — Configurable cooldown between alerts per target
- 📈 **Prometheus metrics** — `check_status`, `check_duration_seconds`, `connection_latency_seconds`
- 🌐 **REST API** — JSON status endpoint for integration with dashboards
- 🔧 **Hot reload** — SIGHUP updates configuration without restart
- 🚦 **Graceful shutdown** — Clean worker drain on SIGINT/SIGTERM

## 🏃 Quick Start

### Prerequisites

- Go 1.21 or later
- Linux or macOS

### Installation

**From source:**

```bash
git clone https://github.com/chensu1234/portbeat.git
cd portbeat
make build
```

**Binary download** (see [Releases](https://github.com/chensu1234/portbeat/releases)):

```bash
# Linux amd64
curl -L -o portbeat https://github.com/chensu1234/portbeat/releases/latest/download/portbeat-linux-amd64
chmod +x portbeat
```

### Configuration

Copy and edit the example configuration:

```bash
cp config/config.yaml.example config/config.yaml
$EDITOR config/config.yaml
```

A minimal config:

```yaml
targets:
  - name: ssh-local
    host: localhost
    port: 22

  - name: nginx-local
    host: localhost
    port: 80

  - name: dns-google
    host: 8.8.8.8
    port: 53
    protocol: udp
```

### Run

```bash
# Normal daemon mode
./portbeat

# One-shot check mode
./portbeat --once

# Custom config path
./portbeat -c /etc/portbeat/config.yaml

# Debug logging
./portbeat -l debug

# Validate config and exit
./portbeat --validate
```

### Docker

```bash
# Build
docker build -t portbeat .

# Run
docker run -p 9090:9090 \
  -v $(pwd)/config/config.yaml:/app/config.yaml \
  -v $(pwd)/var:/app/var \
  portbeat
```

---

## ⚙️ Configuration Reference

### Global Settings

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| `check_interval` | duration | `30s` | Default check interval for all targets |
| `timeout` | duration | `5s` | Default connection timeout |
| `workers` | int | `10` | Number of concurrent scanner goroutines |
| `log_level` | string | `info` | Log level: `debug`, `info`, `warn`, `error` |
| `log_file` | string | `log/portbeat.log` | Log output file path |

### Target Definition

```yaml
targets:
  - name: string           # Unique identifier (required)
    host: string           # Hostname or IP (required)
    port: int              # Port number (required)
    protocol: string       # "tcp" (default) or "udp"
    enabled: bool          # Enable/disable without removing (default: true)
    interval: duration     # Per-target check interval override
    timeout: duration       # Per-target timeout override
```

### Notification Channels

| Channel | Key | Type | Description |
|---------|-----|------|-------------|
| **Slack** | `slack.enabled` | bool | Enable Slack webhook |
| | `slack.webhook_url` | string | Slack incoming webhook URL |
| | `slack.channel` | string | Slack channel name (e.g. `#alerts`) |
| | `slack.username` | string | Bot username |
| **Discord** | `discord.enabled` | bool | Enable Discord webhook |
| | `discord.webhook_url` | string | Discord webhook URL |
| | `discord.username` | string | Bot username |
| **Generic Webhook** | `webhook.enabled` | bool | Enable generic HTTP POST |
| | `webhook.url` | string | Target URL |
| | `webhook.headers` | map | Custom HTTP headers |
| **Rate Limiting** | `notifications.cooldown` | duration | Min time between alerts per target |

### Web API / Metrics

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| `web.enabled` | bool | `true` | Enable HTTP server |
| `web.port` | int | `9090` | HTTP server port |
| `web.status_path` | string | `/status` | JSON status endpoint |
| `metrics.enabled` | bool | `true` | Expose Prometheus metrics |
| `metrics.path` | string | `/metrics` | Prometheus metrics path |

---

## 📋 Command-Line Options

| Option | Env Variable | Description | Default |
|--------|-------------|-------------|---------|
| `-c <path>` | `PORTBEAT_CONFIG` | Config file path | `./config/config.yaml` |
| `-l <level>` | `PORTBEAT_LOG_LEVEL` | Log level | `info` |
| `--interval <duration>` | — | Override global check interval | — |
| `--workers <n>` | — | Override worker pool size | — |
| `--once` | — | Run checks once, print results, exit | `false` |
| `--validate` | — | Validate config file, exit 0 if OK | `false` |
| `-v, --version` | — | Show version number | — |
| `-h, --help` | — | Show help message | — |

---

## 📁 Project Structure

```
portbeat/
├── cmd/
│   └── portbeat/
│       └── main.go              # Entry point, CLI, signal handling
├── internal/
│   ├── model/
│   │   └── target.go            # Target, TargetState, Alert data types
│   ├── config/
│   │   └── config.go            # YAML config loading and validation
│   ├── scanner/
│   │   └── scanner.go           # TCP/UDP connection checking
│   ├── storage/
│   │   └── state.go             # JSON state persistence
│   ├── notifier/
│   │   └── notifier.go          # Slack/Discord/webhook dispatch
│   └── web/
│       └── server.go            # HTTP API + Prometheus /metrics
├── config/
│   └── config.yaml.example      # Annotated example configuration
├── var/                          # Runtime state (gitkeep)
├── log/                          # Log files (gitkeep)
├── docs/
│   └── API.md                   # Web API documentation
├── SPEC.md                      # Project specification
├── README.md
├── CHANGELOG.md
├── LICENSE (MIT)
├── Makefile
├── go.mod
└── .gitignore
```

---

## 🌐 Web API

### GET /

Plain text welcome page.

### GET /status

Returns JSON array of all target states.

```json
[
  {
    "name": "ssh-local",
    "host": "localhost",
    "port": 22,
    "protocol": "tcp",
    "status": "up",
    "latency_ms": 3.2,
    "last_check": "2026-04-06T09:00:00+08:00",
    "last_up": "2026-04-06T09:00:00+08:00",
    "last_down": null,
    "consecutive_failures": 0
  },
  {
    "name": "nginx-local",
    "host": "localhost",
    "port": 80,
    "protocol": "tcp",
    "status": "down",
    "latency_ms": 0,
    "last_check": "2026-04-06T09:00:05+08:00",
    "last_up": "2026-04-06T08:55:00+08:00",
    "last_down": "2026-04-06T09:00:05+08:00",
    "consecutive_failures": 1,
    "error": "connection refused"
  }
]
```

### GET /status/:name

Returns JSON state for a specific target by name.

### GET /metrics

Prometheus text-format metrics:

```
# HELP portbeat_check_status Whether the target is up (1) or down (0)
# TYPE portbeat_check_status gauge
portbeat_check_status{name="ssh-local"} 1
portbeat_check_status{name="nginx-local"} 0

# HELP portbeat_connection_latency_seconds Connection round-trip time in seconds
# TYPE portbeat_connection_latency_seconds gauge
portbeat_connection_latency_seconds{name="ssh-local"} 0.0032

# HELP portbeat_check_duration_seconds How long the check took
# TYPE portbeat_check_duration_seconds gauge
portbeat_check_duration_seconds{name="ssh-local"} 0.0041
```

---

## 📊 Prometheus Metrics

| Metric | Type | Labels | Description |
|--------|------|--------|-------------|
| `portbeat_check_status` | Gauge | `name` | 1=up, 0=down |
| `portbeat_connection_latency_seconds` | Gauge | `name` | RTT in seconds |
| `portbeat_check_duration_seconds` | Gauge | `name` | Check duration in seconds |
| `portbeat_incidents_total` | Counter | `name`, `type` | Total incidents (down/recovered) |
| `portbeat_notifications_total` | Counter | `channel`, `type` | Notifications sent |

---

## 📝 State File

State is persisted to `var/portbeat.state.json` after each check cycle.

```json
{
  "version": 1,
  "updated_at": "2026-04-06T09:00:00+08:00",
  "targets": [
    {
      "name": "ssh-local",
      "host": "localhost",
      "port": 22,
      "protocol": "tcp",
      "status": "up",
      "latency_ms": 3.2,
      "last_check": "2026-04-06T09:00:00+08:00",
      "last_up": "2026-04-06T09:00:00+08:00",
      "last_down": null,
      "consecutive_failures": 0
    }
  ]
}
```

---

## 🔔 Alert Examples

### Slack

```
🚨 [portbeat] Service DOWN: ssh-local
Host: localhost:22 | Protocol: TCP
Error: connection refused
Time: 2026-04-06 09:00:05 +0800
```

### Discord

```
🚨 Healthbeat Alert — Service DOWN

Endpoint: ssh-local (localhost:22)
Error: connection refused
Time: 2026-04-06T09:00:05+08:00
```

---

## 🛠️ Development

```bash
# Build
make build

# Run
make run

# Test
make test

# Lint
make lint

# Clean
make clean
```

---

## 📄 License

MIT License — see [LICENSE](LICENSE) file.

---

## 📝 Changelog

See [CHANGELOG.md](CHANGELOG.md) for version history.
