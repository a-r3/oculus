package executor

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

// EvidenceBundle represents a complete evidence package for a PBT run
type EvidenceBundle struct {
	Manifest       Manifest         `json:"manifest"`
	Results        *ExecutionReport `json:"results"`
	SeedSnapshot   string           `json:"seed_snapshot"`
	ConfigSnapshot string           `json:"config_snapshot"`
}

// Manifest represents the MANIFEST.json structure
type Manifest struct {
	ArtifactID   string            `json:"artifact_id"`
	RunID        string            `json:"run_id"`
	TimestampUTC time.Time         `json:"timestamp_utc"`
	Outputs      []string          `json:"outputs"`
	Checksums    map[string]string `json:"checksums"`
}

// GenerateEvidence creates a complete evidence bundle for a test run
func GenerateEvidence(report *ExecutionReport, outputDir string) error {
	// Create output directory
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("creating output directory: %w", err)
	}

	// Create manifest
	manifest := Manifest{
		ArtifactID:   "pbt-execution",
		RunID:        report.RunID,
		TimestampUTC: report.Timestamp,
		Outputs:      make([]string, 0),
		Checksums:    make(map[string]string),
	}

	// Write execution report
	reportPath := filepath.Join(outputDir, "execution_report.json")
	if err := writeJSON(reportPath, report); err != nil {
		return fmt.Errorf("writing execution report: %w", err)
	}
	manifest.Outputs = append(manifest.Outputs, "execution_report.json")
	manifest.Checksums["execution_report.json"] = computeChecksum(reportPath)

	// Write manifest
	manifestPath := filepath.Join(outputDir, "MANIFEST.json")
	if err := writeJSON(manifestPath, manifest); err != nil {
		return fmt.Errorf("writing manifest: %w", err)
	}

	// Write checksums file
	checksumsPath := filepath.Join(outputDir, "CHECKSUMS.txt")
	if err := writeChecksums(checksumsPath, manifest.Checksums); err != nil {
		return fmt.Errorf("writing checksums: %w", err)
	}

	// Update report evidence path
	report.Evidence = outputDir

	return nil
}

// writeJSON writes data as pretty-printed JSON
func writeJSON(path string, data interface{}) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(data)
}

// writeChecksums writes checksums to a text file
func writeChecksums(path string, checksums map[string]string) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	for filename, checksum := range checksums {
		fmt.Fprintf(file, "%s  %s\n", checksum, filename)
	}

	return nil
}

// computeChecksum computes SHA256 checksum of a file
func computeChecksum(path string) string {
	file, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer file.Close()

	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return ""
	}

	return fmt.Sprintf("%x", hash.Sum(nil))
}
