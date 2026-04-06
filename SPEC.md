# portbeat — Specification

## 1. Project Overview

**Name:** portbeat  
**Type:** Network service monitoring daemon  
**Core Functionality:** Continuously monitors TCP/UDP ports and service availability, tracks connection latency, persists state, and sends alerts on status changes.  
**Target Users:** DevOps engineers, system administrators, and SREs who need lightweight port monitoring without heavy infrastructure.

---

## 2. Functionality Specification

### 2.1 Core Features

- [x] **Multi-target monitoring** — Monitor multiple host:port targets concurrently
- [x] **Protocol support** — TCP connect scanning, UDP probe (ICMP-based)
- [x] **Latency measurement** — Track round-trip time for each successful connection
- [x] **Status tracking** — UP/DOWN/UNKNOWN state machine per target
- [x] **State persistence** — Store last-known state in a local JSON file; survive restarts
- [x] **State-change alerts** — Notify only on transitions (DOWN→UP recovery, UP→DOWN incident)
- [x] **Deduplication** — Rate-limit alerts per target (configurable cool-down period)
- [x] **Configurable intervals** — Per-target or global check interval
- [x] **Timeout control** — Per-target connection timeout
- [x] **Concurrent checks** — Worker pool for parallel scanning (configurable parallelism)
- [x] **Prometheus metrics** — Expose check_duration_seconds, check_status, connection_latency_seconds
- [x] **Web status API** — JSON endpoint returning current status of all targets
- [x] **Notification channels** — Slack webhook, Discord webhook, generic HTTP POST
- [x] **Graceful reload** — SIGHUP reloads configuration without restart
- [x] **Graceful shutdown** — SIGINT/SIGTERM drains workers cleanly

### 2.2 User Interactions

| CLI Flag | Env Variable | Description | Default |
|----------|--------------|-------------|---------|
| `-c` | `PORTBEAT_CONFIG` | Config file path | `./config/config.yaml` |
| `-l` | `PORTBEAT_LOG_LEVEL` | Log level (debug/info/warn/error) | `info` |
| `--interval` | — | Override global check interval | — |
| `--workers` | — | Override worker pool size | — |
| `--once` | — | Run checks once and exit | false |
| `--validate` | — | Validate config and exit | false |
| `-v, --version` | — | Show version | — |
| `-h, --help` | — | Show help | — |

### 2.3 Data Handling

- **State file:** `var/portbeat.state.json` — array of TargetState objects, updated after each check cycle
- **Log file:** `log/portbeat.log` — rolling text log with timestamps
- **Metrics:** In-memory Prometheus metrics ( GaugeVec for status/latency, CounterVec for incidents)
- **Config:** YAML file with targets, notifications, and global settings

### 2.4 Edge Cases

- DNS resolution failure → mark target UNKNOWN, log error, do not alert
- Connection refused → treat as DOWN immediately
- Timeout → treat as DOWN
- SSL/TLS mismatch → treat as DOWN (no certificate validation by default for port checks)
- Target removed from config → retain its state entry until next manual cleanup
- Config file syntax error → exit with descriptive error, no partial load
- Web server port conflict → exit with descriptive error

---

## 3. Project Structure

```
portbeat/
├── cmd/
│   └── portbeat/
│       └── main.go           # Entry point, CLI parsing, signal handling
├── internal/
│   ├── model/
│   │   └── target.go          # Target, TargetState, Alert structs
│   ├── config/
│   │   └── config.go          # YAML config loading + validation
│   ├── scanner/
│   │   └── scanner.go         # TCP/UDP connection checking with timeout
│   ├── storage/
│   │   └── state.go           # JSON state persistence
│   ├── notifier/
│   │   └── notifier.go       # Slack/Discord/generic webhook dispatch
│   └── web/
│       └── server.go          # HTTP status API + Prometheus /metrics
├── config/
│   └── config.yaml.example    # Annotated example configuration
├── var/                        # Runtime data (state files)
│   └── .gitkeep
├── log/                        # Log output
│   └── .gitkeep
├── docs/
│   └── API.md                 # Web API documentation
├── SPEC.md
├── README.md
├── CHANGELOG.md
├── LICENSE
├── Makefile
├── go.mod
└── .gitignore
```

---

## 4. Configuration Schema

```yaml
# Global settings
check_interval: 30s        # Default check interval for all targets
timeout: 5s                # Default connection timeout
workers: 10                # Concurrent scanner goroutines
log_level: info            # debug | info | warn | error
log_file: log/portbeat.log

# Targets — one or more
targets:
  - name: ssh-local
    host: localhost
    port: 22
    enabled: true

  - name: nginx-local
    host: localhost
    port: 80
    interval: 10s           # Per-target override
    timeout: 3s

  - name: dns-google
    host: 8.8.8.8
    port: 53
    protocol: udp

# Notifications
notifications:
  slack:
    enabled: true
    webhook_url: "https://hooks.slack.com/services/xxx"
    channel: "#alerts"
    username: portbeat

  discord:
    enabled: false
    webhook_url: ""

  webhook:
    enabled: false
    url: ""
    headers:
      Authorization: "Bearer token"

  cooldown: 5m              # Minimum time between alerts for same target

# Web dashboard / API
web:
  enabled: true
  port: 9090
  status_path: /status
  metrics_path: /metrics

# Prometheus metrics
metrics:
  enabled: true
  port: 9090
  path: /metrics
```

---

## 5. API Endpoints

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/` | GET | Text welcome page |
| `/status` | GET | JSON array of all target states |
| `/status/:name` | GET | JSON state for named target |
| `/metrics` | GET | Prometheus text format metrics |

**Status Response Example:**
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
    "last_up": "2026-04-06T08:55:00+08:00",
    "last_down": "2026-04-06T08:30:00+08:00",
    "consecutive_failures": 0
  }
]
```

---

## 6. Acceptance Criteria

1. Binary compiles with `go build ./cmd/portbeat` and produces a single static binary
2. Running `./portbeat --validate` on a valid config returns exit 0
3. Running `./portbeat --once` executes one check cycle and prints status
4. State file is created at `var/portbeat.state.json` after first run
5. Web API at `http://localhost:9090/status` returns JSON with all target states
6. Prometheus metrics at `http://localhost:9090/metrics` are parseable
7. Slack/Discord/webhook alerts fire only on state transitions (not every check)
8. SIGHUP reloads configuration and re-reads target list
9. SIGINT/SIGTERM cleanly shuts down workers and persists state
10. README.md contains all sections specified in the task requirements
