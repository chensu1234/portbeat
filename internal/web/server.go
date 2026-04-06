// Package web provides the HTTP API server for status and Prometheus metrics.
package web

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/chensu1234/portbeat/internal/config"
	"github.com/chensu1234/portbeat/internal/model"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Server is the HTTP API server that exposes status and metrics endpoints.
type Server struct {
	cfg         config.WebCfg
	metricsCfg  config.MetricsCfg
	getStates   func() []model.TargetState
	mu          sync.RWMutex

	httpServer *http.Server
}

// Metrics holds Prometheus metric vectors used by portbeat.
type Metrics struct {
	CheckStatus    *prometheus.GaugeVec   // 1=up, 0=down, -1=unknown
	LatencySeconds *prometheus.GaugeVec   // connection latency
	CheckDuration  *prometheus.GaugeVec   // check cycle duration
	IncidentsTotal *prometheus.CounterVec // incident counters
	NotifyTotal    *prometheus.CounterVec // notification counters
}

// NewMetrics creates and registers all Prometheus metrics.
func NewMetrics() *Metrics {
	m := &Metrics{
		CheckStatus: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "portbeat_check_status",
				Help: "Whether the target is up (1) or down (0); -1 for unknown",
			},
			[]string{"name"},
		),
		LatencySeconds: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "portbeat_connection_latency_seconds",
				Help: "TCP/UDP round-trip latency in seconds",
			},
			[]string{"name"},
		),
		CheckDuration: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "portbeat_check_duration_seconds",
				Help: "How long the check took in seconds",
			},
			[]string{"name"},
		),
		IncidentsTotal: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "portbeat_incidents_total",
				Help: "Total number of incidents by type",
			},
			[]string{"name", "type"},
		),
		NotifyTotal: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "portbeat_notifications_total",
				Help: "Total notifications sent by channel and type",
			},
			[]string{"channel", "type"},
		),
	}
	prometheus.MustRegister(m.CheckStatus, m.LatencySeconds, m.CheckDuration, m.IncidentsTotal, m.NotifyTotal)
	return m
}

// New creates a new web Server.
func New(cfg config.WebCfg, metricsCfg config.MetricsCfg, getStates func() []model.TargetState) *Server {
	return &Server{
		cfg:        cfg,
		metricsCfg: metricsCfg,
		getStates:  getStates,
	}
}

// Start begins the HTTP server in a goroutine.
func (s *Server) Start() error {
	mux := http.NewServeMux()

	// Status endpoints
	mux.HandleFunc("/", s.handleIndex)
	mux.HandleFunc(s.cfg.StatusPath, s.handleStatus)
	mux.HandleFunc(s.cfg.StatusPath+"/", s.handleStatusByName)

	// Prometheus metrics
	if s.metricsCfg.Enabled {
		mux.Handle(s.metricsCfg.Path, promhttp.Handler())
	}

	addr := fmt.Sprintf(":%d", s.cfg.Port)
	s.httpServer = &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("web: starting HTTP server on %s", addr)
		if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("web: server error: %v", err)
		}
	}()

	return nil
}

// Stop gracefully shuts down the HTTP server.
func (s *Server) Stop() error {
	if s.httpServer == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return s.httpServer.Shutdown(ctx)
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	fmt.Fprintf(w, "portbeat 1.0.0 — port monitoring daemon\n")
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	states := s.getStates()
	s.mu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(states)
}

func (s *Server) handleStatusByName(w http.ResponseWriter, r *http.Request) {
	// Extract name from path: /status/:name
	name := r.URL.Path[len(s.cfg.StatusPath)+1:]

	s.mu.RLock()
	states := s.getStates()
	s.mu.RUnlock()

	for _, st := range states {
		if st.Name == name {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(st)
			return
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotFound)
	json.NewEncoder(w).Encode(map[string]string{"error": "target not found: " + name})
}

// UpdateMetrics refreshes the Prometheus metrics from current target states.
func (m *Metrics) UpdateMetrics(states []model.TargetState) {
	for _, st := range states {
		var statusVal float64
		switch st.Status {
		case "up":
			statusVal = 1
		case "down":
			statusVal = 0
		default:
			statusVal = -1
		}
		m.CheckStatus.WithLabelValues(st.Name).Set(statusVal)
		m.LatencySeconds.WithLabelValues(st.Name).Set(st.LatencyMs / 1000.0)
	}
}

// IncIncident increments the incident counter for a target.
func (m *Metrics) IncIncident(name string, alertType model.AlertType) {
	m.IncidentsTotal.WithLabelValues(name, string(alertType)).Inc()
}

// IncNotify increments the notification counter.
func (m *Metrics) IncNotify(channel, alertType string) {
	m.NotifyTotal.WithLabelValues(channel, alertType).Inc()
}
