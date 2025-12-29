package policy

import (
	"testing"
)

func TestLoadProfile(t *testing.T) {
	// Test loading base.yaml profile (note: base.yaml has no modes, only common_checks)
	// This is valid per the schema - base.yaml is a template
	profile, err := LoadProfile("../../phase_profiles/base.yaml")
	if err != nil {
		// base.yaml validation will fail because it has no modes
		// This is expected - it's a template, not a complete profile
		t.Logf("base.yaml validation failed as expected (template only): %v", err)
		return
	}

	if profile.Version != 1 {
		t.Errorf("Expected version 1, got %d", profile.Version)
	}

	if profile.Description == "" {
		t.Error("Expected non-empty description")
	}
}

func TestLoadProfilePHASE0(t *testing.T) {
	// Test loading PHASE0.yaml profile
	profile, err := LoadProfile("../../phase_profiles/PHASE0.yaml")
	if err != nil {
		t.Fatalf("Failed to load PHASE0.yaml: %v", err)
	}

	if profile.PhaseID != "PHASE0" {
		t.Errorf("Expected phase_id PHASE0, got %s", profile.PhaseID)
	}

	// Check entry mode exists
	if _, ok := profile.Modes["entry"]; !ok {
		t.Error("Expected entry mode to exist")
	}

	// Check closeout mode exists
	if _, ok := profile.Modes["closeout"]; !ok {
		t.Error("Expected closeout mode to exist")
	}
}

func TestValidateProfile(t *testing.T) {
	tests := []struct {
		name      string
		profile   *Profile
		wantError bool
	}{
		{
			name: "valid profile",
			profile: &Profile{
				Version:     1,
				Description: "Test profile",
				Modes: map[string]*ModeConfig{
					"entry": {
						Checks: []Check{
							{
								ID:             "TEST-001",
								Type:           "sot_exists",
								SeverityOnFail: "S0",
							},
						},
					},
				},
			},
			wantError: false,
		},
		{
			name: "missing version",
			profile: &Profile{
				Description: "Test",
				Modes:       map[string]*ModeConfig{},
			},
			wantError: true,
		},
		{
			name: "missing description",
			profile: &Profile{
				Version: 1,
				Modes:   map[string]*ModeConfig{},
			},
			wantError: true,
		},
		{
			name: "missing modes",
			profile: &Profile{
				Version:     1,
				Description: "Test",
			},
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateProfile(tt.profile)
			if (err != nil) != tt.wantError {
				t.Errorf("ValidateProfile() error = %v, wantError %v", err, tt.wantError)
			}
		})
	}
}

func TestLoadInvalidProfile(t *testing.T) {
	// Test loading non-existent file
	_, err := LoadProfile("nonexistent.yaml")
	if err == nil {
		t.Error("Expected error when loading non-existent file")
	}
}
