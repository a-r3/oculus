package executor

import (
	"encoding/json"
	"fmt"
	"os"
)

// SeedManager manages random seeds for reproducible test execution
type SeedManager struct {
	CurrentSeed int64
	SeedHistory []int64
}

// NewSeedManager creates a new seed manager with the given seed
func NewSeedManager(seed int64) *SeedManager {
	return &SeedManager{
		CurrentSeed: seed,
		SeedHistory: []int64{seed},
	}
}

// GetSeed returns the current seed
func (sm *SeedManager) GetSeed() int64 {
	return sm.CurrentSeed
}

// RecordSeed adds a seed to the history
func (sm *SeedManager) RecordSeed(seed int64) {
	sm.SeedHistory = append(sm.SeedHistory, seed)
}

// SaveSeed saves the seed to a file for later replay
func (sm *SeedManager) SaveSeed(path string) error {
	data := map[string]interface{}{
		"current_seed": sm.CurrentSeed,
		"seed_history": sm.SeedHistory,
	}

	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("creating seed file: %w", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(data); err != nil {
		return fmt.Errorf("encoding seed: %w", err)
	}

	return nil
}

// LoadSeed loads a seed from a file
func (sm *SeedManager) LoadSeed(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("opening seed file: %w", err)
	}
	defer file.Close()

	var data map[string]interface{}
	if err := json.NewDecoder(file).Decode(&data); err != nil {
		return fmt.Errorf("decoding seed: %w", err)
	}

	if seed, ok := data["current_seed"].(float64); ok {
		sm.CurrentSeed = int64(seed)
	}

	if history, ok := data["seed_history"].([]interface{}); ok {
		sm.SeedHistory = make([]int64, len(history))
		for i, h := range history {
			if s, ok := h.(float64); ok {
				sm.SeedHistory[i] = int64(s)
			}
		}
	}

	return nil
}
