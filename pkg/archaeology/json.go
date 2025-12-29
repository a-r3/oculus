package archaeology

import (
	"encoding/json"
)

// SerializeReportJSON serializes an archaeology report to JSON with sorted keys
func SerializeReportJSON(report *ArchaeologyReport) ([]byte, error) {
	// Validate before serializing
	if err := ValidateReport(report); err != nil {
		return nil, err
	}

	return json.MarshalIndent(report, "", "  ")
}
