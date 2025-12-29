package kg

import (
	"fmt"
	"os"
)

// SaveToFile writes the knowledge graph to a JSON file
func (kg *KnowledgeGraph) SaveToFile(path string) error {
	data, err := kg.ToJSON()
	if err != nil {
		return fmt.Errorf("failed to serialize KG: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write file %s: %w", path, err)
	}

	return nil
}

// LoadFromFile reads a knowledge graph from a JSON file
func LoadFromFile(path string) (*KnowledgeGraph, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read file %s: %w", path, err)
	}

	kg, err := FromJSON(data)
	if err != nil {
		return nil, fmt.Errorf("failed to deserialize KG: %w", err)
	}

	return kg, nil
}
