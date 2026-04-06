# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.0.0] — 2026-04-06

### Added

- Initial release
- TCP connect scanning with latency measurement
- UDP ICMP-probe support
- Concurrent worker pool for parallel checks
- State persistence to JSON file (`var/portbeat.state.json`)
- State-change alerting (DOWN→UP recovery, UP→DOWN incident)
- Rate-limiting / cooldown between alerts per target
- Slack webhook notification channel
- Discord webhook notification channel
- Generic HTTP POST webhook with custom headers
- Prometheus metrics (`check_status`, `connection_latency_seconds`, `check_duration_seconds`, etc.)
- REST API (`/status`, `/status/:name`, `/metrics`)
- Hot config reload on SIGHUP
- Graceful shutdown on SIGINT/SIGTERM
- Per-target interval and timeout overrides
- Global and per-target configuration options
