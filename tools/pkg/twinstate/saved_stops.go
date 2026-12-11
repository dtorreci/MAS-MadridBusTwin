package twinstate

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// SavedStop represents one operator-bookmarked EMT Madrid stop.
type SavedStop struct {
	StopID   string  `json:"stop_id"`
	StopName string  `json:"stop_name"`
	Lat      float64 `json:"lat,omitempty"`
	Lon      float64 `json:"lon,omitempty"`
	AddedAt  string  `json:"added_at,omitempty"`
}

// DefaultSeedStops are Madrid's iconic multi-line hubs seeded on first run.
var DefaultSeedStops = []SavedStop{
	{StopID: "72", StopName: "Cibeles", Lat: 40.4193, Lon: -3.6931},
	{StopID: "85", StopName: "Atocha", Lat: 40.4083, Lon: -3.6915},
	{StopID: "188", StopName: "Moncloa", Lat: 40.4351, Lon: -3.7191},
}

// SavedStopsStore manages atomic 0600 JSON persistence for saved stops.
type SavedStopsStore struct {
	path string
	mu   sync.Mutex
}

// DefaultSavedStopsPath returns ${HOME}/.config/madridbus-gateway/saved_stops.json.
func DefaultSavedStopsPath() string {
	home, err := os.UserHomeDir()
	if err != nil || strings.TrimSpace(home) == "" {
		home = "/tmp"
	}
	return filepath.Join(home, ".config", "madridbus-gateway", "saved_stops.json")
}

// NewSavedStopsStore opens or seeds saved_stops.json atomically (mode 0600).
func NewSavedStopsStore(path string) (*SavedStopsStore, error) {
	if strings.TrimSpace(path) == "" {
		path = DefaultSavedStopsPath()
	}
	st := &SavedStopsStore{path: path}
	if _, err := os.Stat(path); os.IsNotExist(err) {
		now := time.Now().UTC().Format(time.RFC3339)
		seed := make([]SavedStop, len(DefaultSeedStops))
		for i, s := range DefaultSeedStops {
			s.AddedAt = now
			seed[i] = s
		}
		if err := st.writeLocked(seed); err != nil {
			return nil, err
		}
	}
	return st, nil
}

// Path returns the backing file path.
func (s *SavedStopsStore) Path() string {
	return s.path
}

// List returns the saved stops slice.
func (s *SavedStopsStore) List() ([]SavedStop, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.readLocked()
}

// Replace overwrites the saved stops list atomically.
func (s *SavedStopsStore) Replace(stops []SavedStop) ([]SavedStop, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	clean := dedupStops(stops)
	if err := s.writeLocked(clean); err != nil {
		return nil, err
	}
	return clean, nil
}

// Add appends or updates a saved stop atomically.
func (s *SavedStopsStore) Add(stop SavedStop) ([]SavedStop, error) {
	stop.StopID = strings.TrimSpace(stop.StopID)
	if stop.StopID == "" {
		return nil, fmt.Errorf("stop_id is required")
	}
	if strings.TrimSpace(stop.StopName) == "" {
		stop.StopName = "Parada " + stop.StopID
	}
	if stop.AddedAt == "" {
		stop.AddedAt = time.Now().UTC().Format(time.RFC3339)
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	cur, err := s.readLocked()
	if err != nil {
		return nil, err
	}
	updated := false
	for i := range cur {
		if cur[i].StopID == stop.StopID {
			cur[i] = stop
			updated = true
			break
		}
	}
	if !updated {
		cur = append(cur, stop)
	}
	if err := s.writeLocked(cur); err != nil {
		return nil, err
	}
	return cur, nil
}

// Remove deletes a stop by stop_id atomically.
func (s *SavedStopsStore) Remove(stopID string) ([]SavedStop, error) {
	stopID = strings.TrimSpace(stopID)
	s.mu.Lock()
	defer s.mu.Unlock()
	cur, err := s.readLocked()
	if err != nil {
		return nil, err
	}
	out := make([]SavedStop, 0, len(cur))
	for _, st := range cur {
		if st.StopID != stopID {
			out = append(out, st)
		}
	}
	if err := s.writeLocked(out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *SavedStopsStore) readLocked() ([]SavedStop, error) {
	raw, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return append([]SavedStop{}, DefaultSeedStops...), nil
		}
		return nil, err
	}
	var payload struct {
		Stops []SavedStop `json:"stops"`
	}
	if err := json.Unmarshal(raw, &payload); err == nil && payload.Stops != nil {
		return payload.Stops, nil
	}
	var direct []SavedStop
	if err := json.Unmarshal(raw, &direct); err != nil {
		return nil, fmt.Errorf("parse saved stops %s: %w", s.path, err)
	}
	return direct, nil
}

func (s *SavedStopsStore) writeLocked(stops []SavedStop) error {
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("mkdir %s: %w", dir, err)
	}
	payload := struct {
		UpdatedAt string      `json:"updated_at"`
		Stops     []SavedStop `json:"stops"`
	}{
		UpdatedAt: time.Now().UTC().Format(time.RFC3339),
		Stops:     stops,
	}
	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')

	tmp, err := os.CreateTemp(dir, ".saved_stops_*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()

	if err := tmp.Chmod(0600); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, s.path); err != nil {
		return err
	}
	cleanup = false
	return os.Chmod(s.path, 0600)
}

func dedupStops(stops []SavedStop) []SavedStop {
	seen := make(map[string]bool, len(stops))
	out := make([]SavedStop, 0, len(stops))
	now := time.Now().UTC().Format(time.RFC3339)
	for _, st := range stops {
		st.StopID = strings.TrimSpace(st.StopID)
		if st.StopID == "" || seen[st.StopID] {
			continue
		}
		seen[st.StopID] = true
		if strings.TrimSpace(st.StopName) == "" {
			st.StopName = "Parada " + st.StopID
		}
		if st.AddedAt == "" {
			st.AddedAt = now
		}
		out = append(out, st)
	}
	return out
}
