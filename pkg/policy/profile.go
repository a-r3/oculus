package policy

import (
	"encoding/json"
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Profile represents a complete policy profile loaded from YAML
type Profile struct {
	Version      int                    `yaml:"version" json:"version"`
	PhaseID      string                 `yaml:"phase_id,omitempty" json:"phase_id,omitempty"`
	Description  string                 `yaml:"description" json:"description"`
	Common       *CommonConfig          `yaml:"common,omitempty" json:"common,omitempty"`
	CommonChecks map[string][]Check     `yaml:"common_checks,omitempty" json:"common_checks,omitempty"`
	Modes        map[string]*ModeConfig `yaml:"modes" json:"modes"`
}

// CommonConfig contains common configuration shared across modes
type CommonConfig struct {
	RequiredRoots []string `yaml:"required_roots,omitempty" json:"required_roots,omitempty"`
	EvidenceHash  string   `yaml:"evidence_hash,omitempty" json:"evidence_hash,omitempty"`
}

// ModeConfig represents the configuration for a specific mode (entry/closeout)
type ModeConfig struct {
	InheritFrom   string   `yaml:"inherit_from,omitempty" json:"inherit_from,omitempty"`
	RequiredDirs  []string `yaml:"required_dirs,omitempty" json:"required_dirs,omitempty"`
	RequiredFiles []string `yaml:"required_files,omitempty" json:"required_files,omitempty"`
	OptionalFiles []string `yaml:"optional_files_exist,omitempty" json:"optional_files,omitempty"`
	Checks        []Check  `yaml:"checks" json:"checks"`
}

// Check represents a single policy check definition
type Check struct {
	ID             string   `yaml:"id" json:"id"`
	Type           string   `yaml:"type" json:"type"`
	SeverityOnFail string   `yaml:"severity_on_fail" json:"severity_on_fail"`
	SsotBasis      string   `yaml:"ssot_basis,omitempty" json:"ssot_basis,omitempty"`
	EvidencePaths  []string `yaml:"evidence_paths,omitempty" json:"evidence_paths,omitempty"`

	// Type-specific fields
	Files             []string `yaml:"files,omitempty" json:"files,omitempty"`
	Path              string   `yaml:"path,omitempty" json:"path,omitempty"`
	Cmd               string   `yaml:"cmd,omitempty" json:"cmd,omitempty"`
	ExpectedRC        int      `yaml:"expected_rc,omitempty" json:"expected_rc,omitempty"`
	ExpectStdoutRegex string   `yaml:"expect_stdout_regex,omitempty" json:"expect_stdout_regex,omitempty"`
	ExpectStderrRegex string   `yaml:"expect_stderr_regex,omitempty" json:"expect_stderr_regex,omitempty"`
}

// LoadProfile loads and parses a YAML policy profile from the given path
func LoadProfile(path string) (*Profile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading profile file: %w", err)
	}

	var profile Profile
	if err := yaml.Unmarshal(data, &profile); err != nil {
		return nil, fmt.Errorf("parsing YAML: %w", err)
	}

	if err := ValidateProfile(&profile); err != nil {
		return nil, fmt.Errorf("validating profile: %w", err)
	}

	return &profile, nil
}

// ValidateProfile ensures the profile has all required fields
func ValidateProfile(p *Profile) error {
	if p.Version == 0 {
		return fmt.Errorf("missing required field: version")
	}

	if p.Description == "" {
		return fmt.Errorf("missing required field: description")
	}

	if p.Modes == nil || len(p.Modes) == 0 {
		return fmt.Errorf("missing required field: modes")
	}

	// Validate each mode
	for modeName, modeConfig := range p.Modes {
		if modeConfig == nil {
			return fmt.Errorf("mode %s is nil", modeName)
		}

		// Validate checks
		for i, check := range modeConfig.Checks {
			if check.ID == "" {
				return fmt.Errorf("mode %s, check %d: missing required field 'id'", modeName, i)
			}
			if check.Type == "" {
				return fmt.Errorf("mode %s, check %s: missing required field 'type'", modeName, check.ID)
			}
			if check.SeverityOnFail == "" {
				return fmt.Errorf("mode %s, check %s: missing required field 'severity_on_fail'", modeName, check.ID)
			}
		}
	}

	return nil
}

// ToJSON serializes the profile to JSON
func (p *Profile) ToJSON() ([]byte, error) {
	return json.MarshalIndent(p, "", "  ")
}
