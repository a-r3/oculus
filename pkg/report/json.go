package report

import (
	"encoding/json"
	"fmt"
	"os"
)

// ToJSON serializes the report to JSON with canonical formatting
func (r *GateReport) ToJSON() ([]byte, error) {
	return json.MarshalIndent(r, "", "  ")
}

// WriteJSONFile writes the JSON report to the specified path
func (r *GateReport) WriteJSONFile(path string) error {
	data, err := r.ToJSON()
	if err != nil {
		return fmt.Errorf("marshalling report: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("writing report file: %w", err)
	}

	return nil
}
