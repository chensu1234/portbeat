// Package scanner implements TCP/UDP port connectivity checks.
package scanner

import (
	"context"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/chensu1234/portbeat/internal/model"
)

// Result holds the outcome of a single port check.
type Result struct {
	Target   model.Target // The target that was checked
	Up       bool          // Whether the target responded
	Latency  time.Duration // Round-trip latency (0 if failed)
	Error    string        // Error message if failed
}

// Scanner checks the connectivity of configured targets.
type Scanner struct {
	defaultTimeout time.Duration
	workers        int
}

// New creates a new Scanner with the given default timeout and worker count.
func New(defaultTimeout time.Duration, workers int) *Scanner {
	return &Scanner{
		defaultTimeout: defaultTimeout,
		workers:        workers,
	}
}

// Check performs a connectivity check on a single target.
// It measures latency for TCP connections and probes UDP with ICMP.
func (s *Scanner) Check(target model.Target) Result {
	timeout := s.defaultTimeout
	if target.Timeout > 0 {
		timeout = target.Timeout
	}

	switch strings.ToLower(target.Protocol) {
	case "udp":
		return s.checkUDP(target, timeout)
	default:
		return s.checkTCP(target, timeout)
	}
}

// checkTCP attempts a TCP connection and measures latency.
func (s *Scanner) checkTCP(target model.Target, timeout time.Duration) Result {
	addr := fmt.Sprintf("%s:%d", target.Host, target.Port)

	// Use DialTimeout to get latency measurement
	start := time.Now()
	conn, err := net.DialTimeout("tcp", addr, timeout)
	latency := time.Since(start)

	if err != nil {
		// Classify the error for better debugging
		errMsg := err.Error()
		if strings.Contains(errMsg, "connection refused") {
			return Result{Target: target, Up: false, Latency: 0, Error: "connection refused"}
		}
		if strings.Contains(errMsg, "timeout") {
			return Result{Target: target, Up: false, Latency: 0, Error: "connection timeout"}
		}
		if strings.Contains(errMsg, "no such host") {
			return Result{Target: target, Up: false, Latency: 0, Error: "DNS lookup failed: " + errMsg}
		}
		return Result{Target: target, Up: false, Latency: 0, Error: errMsg}
	}
	defer conn.Close()

	return Result{Target: target, Up: true, Latency: latency, Error: ""}
}

// checkUDP sends a UDP packet and uses ICMP to detect unreachability.
// Note: This is a best-effort approach; full UDP verification requires
// application-level responses.
func (s *Scanner) checkUDP(target model.Target, timeout time.Duration) Result {
	addr := fmt.Sprintf("%s:%d", target.Host, target.Port)

	start := time.Now()

	// Use DialUDP to get a *net.UDPConn which supports ReadFrom
	raddr, err := net.ResolveUDPAddr("udp", addr)
	if err != nil {
		return Result{Target: target, Up: false, Latency: 0, Error: fmt.Sprintf("failed to resolve UDP address: %v", err)}
	}

	conn, err := net.DialTimeout("udp", addr, timeout)
	if err != nil {
		latency := time.Since(start)
		errMsg := err.Error()
		if strings.Contains(errMsg, "connection refused") {
			return Result{Target: target, Up: false, Latency: latency, Error: "port unreachable (closed or filtered)"}
		}
		if strings.Contains(errMsg, "timeout") || strings.Contains(errMsg, "i/o timeout") {
			return Result{Target: target, Up: false, Latency: timeout, Error: "UDP probe: no ICMP response (port may be open or filtered)"}
		}
		return Result{Target: target, Up: false, Latency: latency, Error: errMsg}
	}
	defer conn.Close()

	udpConn, ok := conn.(*net.UDPConn)
	if !ok {
		return Result{Target: target, Up: false, Latency: 0, Error: "internal error: unexpected connection type"}
	}

	// Write a zero-byte packet to trigger any potential ICMP response
	_, werr := udpConn.WriteToUDP([]byte{}, raddr)
	_ = werr

	latency := time.Since(start)

	// Read response (ICMP unreachable would arrive here)
	udpConn.SetReadDeadline(time.Now().Add(timeout))
	buf := make([]byte, 1024)
	_, _, rerr := udpConn.ReadFromUDP(buf)
	if rerr != nil {
		if netErr, ok := rerr.(net.Error); ok && netErr.Timeout() {
			// Timeout on read means no ICMP received — port is likely open
			return Result{Target: target, Up: true, Latency: latency, Error: ""}
		}
		// Some error — treat as potentially open
		return Result{Target: target, Up: true, Latency: latency, Error: ""}
	}

	return Result{Target: target, Up: true, Latency: latency, Error: ""}
}

// CheckWithContext is like Check but respects context cancellation.
// It returns immediately if the context is cancelled.
func (s *Scanner) CheckWithContext(ctx context.Context, target model.Target) (Result, error) {
	type result struct {
		r Result
		e error
	}

	ch := make(chan result, 1)
	go func() {
		r := s.Check(target)
		ch <- result{r: r}
	}()

	select {
	case <-ctx.Done():
		return Result{Target: target, Up: false, Latency: 0, Error: "check cancelled"}, ctx.Err()
	case res := <-ch:
		return res.r, res.e
	}
}

// ResolveHost attempts DNS resolution for a hostname.
func ResolveHost(host string) (net.IP, error) {
	ips, err := net.LookupIP(host)
	if err != nil {
		return nil, fmt.Errorf("DNS lookup failed for %q: %w", host, err)
	}
	if len(ips) == 0 {
		return nil, fmt.Errorf("no DNS records found for %q", host)
	}
	return ips[0], nil
}
