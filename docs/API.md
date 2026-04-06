# portbeat Web API Documentation

## Base URL

```
http://localhost:9090
```

## Endpoints

---

### GET /

Plain text welcome page.

**Response:**
```
portbeat 1.0.0 — port monitoring daemon
```

---

### GET /status

Returns the current state of all monitored targets.

**Response Headers:**
```
Content-Type: application/json
```

**Response Body:**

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
  },
  {
    "name": "dns-google-udp",
    "host": "8.8.8.8",
    "port": 53,
    "protocol": "udp",
    "status": "unknown",
    "latency_ms": 0,
    "last_check": "2026-04-06T09:00:10+08:00",
    "last_up": null,
    "last_down": null,
    "consecutive_failures": 0,
    "error": "UDP probe: no ICMP response"
  }
]
```

**Status Values:**

| Value | Description |
|-------|-------------|
| `up` | Target responded successfully |
| `down` | Connection failed or timed out |
| `unknown` | Initial state or DNS resolution failed |

---

### GET /status/:name

Returns the state of a specific target by its `name`.

**Path Parameters:**

| Parameter | Type | Description |
|-----------|------|-------------|
| `name` | string | The target's unique name |

**Response (200 OK):**

```json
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
```

**Response (404 Not Found):**

```json
{
  "error": "target not found: nonexistent"
}
```

---

### GET /metrics

Prometheus text-format metrics endpoint.

**Response Headers:**
```
Content-Type: text/plain; version=0.0.4; charset=utf-8
```

**Response Body:**

```
# HELP portbeat_check_status Whether the target is up (1) or down (0)
# TYPE portbeat_check_status gauge
portbeat_check_status{name="ssh-local"} 1
portbeat_check_status{name="nginx-local"} 0
portbeat_check_status{name="dns-google-udp"} -1

# HELP portbeat_connection_latency_seconds TCP/UDP round-trip time in seconds
# TYPE portbeat_connection_latency_seconds gauge
portbeat_connection_latency_seconds{name="ssh-local"} 0.0032

# HELP portbeat_check_duration_seconds How long the full check cycle took
# TYPE portbeat_check_duration_seconds gauge
portbeat_check_duration_seconds{name="ssh-local"} 0.0041

# HELP portbeat_incidents_total Total number of incidents by type
# TYPE portbeat_incidents_total counter
portbeat_incidents_total{name="nginx-local",type="down"} 5
portbeat_incidents_total{name="nginx-local",type="recovered"} 4

# HELP portbeat_notifications_total Total notifications sent
# TYPE portbeat_notifications_total counter
portbeat_notifications_total{channel="slack",type="down"} 3
portbeat_notifications_total{channel="slack",type="recovered"} 2
```

---

## Error Responses

All JSON endpoints may return:

| Status | Content-Type | Body |
|--------|-------------|------|
| `404` | `application/json` | `{"error": "target not found: <name>"}` |
| `500` | `application/json` | `{"error": "internal server error"}` |
| `503` | `application/json` | `{"error": "service unavailable"}` |

---

## Rate Limiting

There is no built-in rate limiting on the API. Restrict access using your network firewall or a reverse proxy (nginx, Caddy, etc.) if needed.

---

## Integration Examples

### cURL

```bash
# Get all status
curl http://localhost:9090/status

# Get specific target
curl http://localhost:9090/status/ssh-local

# Get Prometheus metrics
curl http://localhost:9090/metrics
```

### Prometheus Scrape Config

```yaml
scrape_configs:
  - job_name: 'portbeat'
    static_configs:
      - targets: ['localhost:9090']
    metrics_path: /metrics
```

### Grafana Dashboard

Import dashboard JSON from the [Grafana Dashboard ID: 20051](https://grafana.com/grafana/dashboards/20051) or create your own using the metrics above.

Key queries:

- **Current status:** `portbeat_check_status{name="$target"}`
- **Latency P50:** `quantile(0.5, portbeat_connection_latency_seconds{name="$target"})`
- **Uptime %:** `sum(portbeat_check_status{name="$target"}) / count(portbeat_check_status{name="$target"}) * 100`
