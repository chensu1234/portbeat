// Package storage handles persisting and loading portbeat's check state.
package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/chensu1234/portbeat/internal/model"
)

// Store persists target states to disk and loads them on restart.
type Store struct {
	path    string
	mu      sync.RWMutex
	current []model.TargetState
}

// New creates a Store that persists state to the given file path.
func New(stateFile string) *Store {
	// Ensure the parent directory exists
	dir := filepath.Dir(stateFile)
	if err := os.MkdirAll(dir, 0755); err != nil {
		// Log but don't fail — we'll create the dir on next save
	}
	return &Store{path: stateFile}
}

// Load reads the persisted state from disk. Returns nil if no state file exists.
func (s *Store) Load() ([]model.TargetState, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if _, err := os.Stat(s.path); os.IsNotExist(err) {
		return nil, nil // No prior state
	}

	data, err := os.ReadFile(s.path)
	if err != nil {
		return nil, fmt.Errorf("failed to read state file: %w", err)
	}

	var sf model.StateFile
	if err := json.Unmarshal(data, &sf); err != nil {
		return nil, fmt.Errorf("failed to parse state file: %w", err)
	}

	return sf.Targets, nil
}

// Save atomically writes the current state to disk.
func (s *Store) Save(states []model.TargetState) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	sf := model.StateFile{
		Version:   1,
		UpdatedAt: time.Now(),
		Targets:   states,
	}

	data, err := json.MarshalIndent(sf, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal state: %w", err)
	}

	// Write to temp file then rename for atomicity
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return fmt.Errorf("failed to write state file: %w", err)
	}
	if err := os.Rename(tmp, s.path); err != nil {
		return fmt.Errorf("failed to rename state file: %w", err)
	}

	s.current = states
	return nil
}

// Get returns a copy of the current in-memory states.
func (s *Store) Get() []model.TargetState {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]model.TargetState, len(s.current))
	copy(result, s.current)
	return result
}

// GetByName returns the state for a specific target by name.
func (s *Store) GetByName(name string) *model.TargetState {
	for _, st := range s.Get() {
		if st.Name == name {
			return &st
		}
	}
	return nil
}

// InitStates creates initial TargetState entries from a list of Targets,
// preserving any existing state for targets that were already being monitored.
func InitStates(targets []model.Target, prev []model.TargetState) []model.TargetState {
	// Build a map of previous states by name
	prevMap := make(map[string]model.TargetState)
	for _, ps := range prev {
		prevMap[ps.Name] = ps
	}

	states := make([]model.TargetState, 0, len(targets))
	for _, t := range targets {
		st := model.TargetState{
			Name:     t.Name,
			Host:     t.Host,
			Port:     t.Port,
			Protocol: t.Protocol,
			Status:   "unknown",
		}

		// Carry over previous state if target existed
		if ps, ok := prevMap[t.Name]; ok {
			st.Status = ps.Status
			st.LastUp = ps.LastUp
			st.LastDown = ps.LastDown
			st.ConsecutiveFailures = ps.ConsecutiveFailures
			st.LatencyMs = ps.LatencyMs
		}

		states = append(states, st)
	}
	return states
}
