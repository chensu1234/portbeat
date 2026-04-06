// portbeat is a lightweight TCP/UDP port monitoring daemon with
// latency tracking, state persistence, and multi-channel alerting.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/chensu1234/portbeat/internal/config"
	"github.com/chensu1234/portbeat/internal/model"
	"github.com/chensu1234/portbeat/internal/notifier"
	"github.com/chensu1234/portbeat/internal/scanner"
	"github.com/chensu1234/portbeat/internal/storage"
	"github.com/chensu1234/portbeat/internal/web"
)

// Version is set at build time via ldflags.
var Version = "1.0.0"

// Logger provides leveled logging.
type Logger struct {
	level   int
	logFile *os.File
}

const (
	LDEBUG = 0
	LINFO  = 1
	LWARN  = 2
	LERROR = 3
)

func parseLogLevel(s string) int {
	switch strings.ToLower(s) {
	case "debug": return LDEBUG
	case "info":  return LINFO
	case "warn", "warning": return LWARN
	case "error": return LERROR
	default:      return LINFO
	}
}

func (l *Logger) log(level int, format string, args ...interface{}) {
	if level < l.level {
		return
	}
	prefix := [...]string{"DEBUG", "INFO", "WARN", "ERROR"}[level]
	msg := fmt.Sprintf(format, args...)
	ts := time.Now().Format("2006-01-02 15:04:05")
	line := fmt.Sprintf("[%s] [%s] %s\n", ts, prefix, msg)
	fmt.Print(line)
	if l.logFile != nil {
		l.logFile.WriteString(line)
	}
}

func (l *Logger) Debug(format string, args ...interface{}) { l.log(LDEBUG, format, args...) }
func (l *Logger) Info(format string, args ...interface{})  { l.log(LINFO, format, args...) }
func (l *Logger) Warn(format string, args ...interface{})  { l.log(LWARN, format, args...) }
func (l *Logger) Error(format string, args ...interface{}) { l.log(LERROR, format, args...) }

var logger *Logger

// =============================================================================
// Main
// =============================================================================

func main() {
	// CLI flags
	configPath := flag.String("c", "config/config.yaml", "Path to configuration file")
	logLevel := flag.String("l", "", "Log level (debug, info, warn, error)")
	intervalOverride := flag.Duration("interval", 0, "Override global check interval")
	workersOverride := flag.Int("workers", 0, "Override worker pool size")
	runOnce := flag.Bool("once", false, "Run checks once and exit")
	validate := flag.Bool("validate", false, "Validate config and exit")
	showVersion := flag.Bool("version", false, "Show version")
	flag.Parse()

	if *showVersion {
		fmt.Printf("portbeat %s\n", Version)
		os.Exit(0)
	}

	// Load configuration
	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "config error: %v\n", err)
		os.Exit(1)
	}

	if *validate {
		fmt.Println("configuration is valid")
		os.Exit(0)
	}

	// Override from CLI flags
	if *logLevel != "" {
		cfg.LogLevel = *logLevel
	}
	if *intervalOverride > 0 {
		cfg.CheckInterval = *intervalOverride
	}
	if *workersOverride > 0 {
		cfg.Workers = *workersOverride
	}

	// Initialize logger
	logger = &Logger{level: parseLogLevel(cfg.LogLevel)}
	if cfg.LogFile != "" {
		// Ensure log directory exists
		logDir := cfg.LogFile[:strings.LastIndex(cfg.LogFile, "/")]
		if logDir != "" {
			os.MkdirAll(logDir, 0755)
		}
		f, err := os.OpenFile(cfg.LogFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err == nil {
			logger.logFile = f
			defer f.Close()
		}
	}

	logger.Info("portbeat %s starting...", Version)
	logger.Info("config: %s", *configPath)
	logger.Info("check_interval=%s, timeout=%s, workers=%d",
		cfg.CheckInterval, cfg.Timeout, cfg.Workers)

	// Initialize components
	store := storage.New(cfg.StateFile)
	scnr := scanner.New(cfg.Timeout, cfg.Workers)
	notify := notifier.New(cfg.Notifications)

	// Load previous state
	prevStates, err := store.Load()
	if err != nil {
		logger.Warn("failed to load previous state: %v", err)
	}
	logger.Info("loaded %d previous state entries", len(prevStates))

	// Initialize target states
	enabledTargets := filterEnabled(cfg.Targets)
	states := storage.InitStates(enabledTargets, prevStates)

	// Build state map for quick lookup
	stateMap := buildStateMap(states)

	// Initialize metrics
	metrics := web.NewMetrics()

	// Initialize web server
	var webServer *web.Server
	if cfg.Web.Enabled || cfg.Metrics.Enabled {
		getStates := func() []model.TargetState {
			return store.Get()
		}
		webServer = web.New(cfg.Web, cfg.Metrics, getStates)
		if err := webServer.Start(); err != nil {
			logger.Error("failed to start web server: %v", err)
		}
	}

	// --- Signal handling ---
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)

	// Channel to signal the check loop to stop
	stopChan := make(chan struct{})
	var wg sync.WaitGroup

	// --- Check loop ---
	check := func() {
		cycleStart := time.Now()
		logger.Debug("check cycle starting...")

		// Run all checks concurrently using worker pool
		tasks := make(chan model.Target, len(enabledTargets))
		results := make(chan scanner.Result, len(enabledTargets))

		// Spawn workers
		for i := 0; i < cfg.Workers; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for t := range tasks {
					results <- scnr.Check(t)
				}
			}()
		}

		// Enqueue tasks
		go func() {
			for _, t := range enabledTargets {
				tasks <- t
			}
			close(tasks)
		}()

		// Wait for all workers to finish
		go func() {
			wg.Wait()
			close(results)
		}()

		// Collect results and update state
		for res := range results {
			st := stateMap[res.Target.Name]
			st.LastCheck = timeNowPtr()
			st.LatencyMs = float64(res.Latency.Milliseconds())

			prevStatus := st.Status

			if res.Up {
				st.Status = "up"
				st.LastUp = timeNowPtr()
				st.ConsecutiveFailures = 0
				st.Error = ""

				// Recovery alert
				if prevStatus == "down" {
					logger.Info("recovered: %s (%s:%d) latency=%s",
						st.Name, st.Host, st.Port, res.Latency)
					alert := model.Alert{
						Type:      model.AlertRecovered,
						Name:      st.Name,
						Host:      st.Host,
						Port:      st.Port,
						Protocol:  st.Protocol,
						Message:   fmt.Sprintf("Service recovered: %s:%d", st.Host, st.Port),
						Details:   fmt.Sprintf("Latency: %s", res.Latency),
						Timestamp: time.Now(),
					}
					if notify.Notify(alert) {
						metrics.IncIncident(st.Name, model.AlertRecovered)
						metrics.IncNotify("all", string(model.AlertRecovered))
					}
				}
			} else {
				st.Status = "down"
				st.LastDown = timeNowPtr()
				st.ConsecutiveFailures++
				st.Error = res.Error

				// Down alert — fire only on state transition
				if prevStatus != "down" {
					logger.Warn("down: %s (%s:%d) — %s",
						st.Name, st.Host, st.Port, res.Error)
					alert := model.Alert{
						Type:      model.AlertDown,
						Name:      st.Name,
						Host:      st.Host,
						Port:      st.Port,
						Protocol:  st.Protocol,
						Message:   fmt.Sprintf("Service DOWN: %s:%d", st.Host, st.Port),
						Details:   res.Error,
						Timestamp: time.Now(),
					}
					if notify.Notify(alert) {
						metrics.IncIncident(st.Name, model.AlertDown)
						metrics.IncNotify("all", string(model.AlertDown))
					}
				}
			}

			stateMap[res.Target.Name] = st
			metrics.UpdateMetrics([]model.TargetState{st})
		}

		// Save state
		allStates := make([]model.TargetState, 0, len(stateMap))
		for _, st := range stateMap {
			allStates = append(allStates, st)
		}
		if err := store.Save(allStates); err != nil {
			logger.Error("failed to save state: %v", err)
		}

		logger.Debug("check cycle completed in %s", time.Since(cycleStart))
	}

	// Handle signals
	go func() {
		for sig := range sigChan {
			switch sig {
			case syscall.SIGINT, syscall.SIGTERM:
				logger.Info("shutting down...")
				close(stopChan)
				wg.Wait()
				if webServer != nil {
					webServer.Stop()
				}
				logger.Info("portbeat stopped")
				os.Exit(0)

			case syscall.SIGHUP:
				logger.Info("reloading configuration...")
				newCfg, err := config.Load(*configPath)
				if err != nil {
					logger.Error("failed to reload config: %v", err)
					continue
				}
				cfg = newCfg
				logger.Info("config reloaded: %d targets", len(cfg.Targets))
			}
		}
	}()

	// One-shot mode
	if *runOnce {
		check()
		printStatus(stateMap)
		os.Exit(0)
	}

	// Daemon mode — run check loop
	logger.Info("entering daemon mode, monitoring %d targets", len(enabledTargets))

	// Run first check immediately
	check()
	printStatus(stateMap)

	// Scheduled re-check
	ticker := time.NewTicker(cfg.CheckInterval)
	defer ticker.Stop()

	for {
		select {
		case <-stopChan:
			return
		case <-ticker.C:
			check()
			// Periodically print status summary
			_ = printStatus
		}
	}
}

// =============================================================================
// Helpers
// =============================================================================

// timeNowPtr returns a pointer to the current time (avoids copying in hot paths).
func timeNowPtr() *time.Time {
	t := time.Now()
	return &t
}

// filterEnabled returns only enabled targets from the list.
func filterEnabled(targets []model.Target) []model.Target {
	result := make([]model.Target, 0, len(targets))
	for _, t := range targets {
		if t.Enabled {
			result = append(result, t)
		}
	}
	return result
}

// buildStateMap creates a map of target name -> state for fast lookup.
func buildStateMap(states []model.TargetState) map[string]model.TargetState {
	m := make(map[string]model.TargetState, len(states))
	for _, st := range states {
		m[st.Name] = st
	}
	return m
}

// printStatus outputs a human-readable status table.
func printStatus(m map[string]model.TargetState) {
	fmt.Println()
	fmt.Println("=== portbeat status ===")
	if len(m) == 0 {
		fmt.Println("  (no targets)")
	}
	for _, st := range m {
		icon := "✅"
		if st.Status == "down" {
			icon = "❌"
		} else if st.Status == "unknown" {
			icon = "❓"
		}
		latStr := fmt.Sprintf("%.1fms", st.LatencyMs)
		fmt.Printf("  %s %-20s %s:%-5d %s\n", icon, st.Name, st.Host, st.Port, latStr)
	}
	fmt.Println()
}

// jsonMarshal is a convenience wrapper for json.MarshalIndent.
func jsonMarshal(v interface{}) string {
	b, _ := json.MarshalIndent(v, "", "  ")
	return string(b)
}
