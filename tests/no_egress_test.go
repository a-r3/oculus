package tests

import (
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	"gopkg.in/yaml.v3"
)

// ProfileConfig represents the minimal structure we care about in base.yaml
type ProfileConfig struct {
	Network struct {
		Enabled bool `yaml:"enabled"`
	} `yaml:"network"`
}

// TestNoEgressPolicy verifies that the project's base governance profile
// explicitly disables network access by default.
func TestNoEgressPolicy(t *testing.T) {
	// Locate the project root relative to tests/ directory
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get working directory: %v", err)
	}

	// Traverse up to find .antigravity
	rootPath := findRoot(t, wd)
	profilePath := filepath.Join(rootPath, ".antigravity", "profiles", "base.yaml")

	data, err := os.ReadFile(profilePath)
	if err != nil {
		t.Fatalf("Failed to read base profile from %s: %v", profilePath, err)
	}

	var config ProfileConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		t.Fatalf("Failed to parse base profile YAML: %v", err)
	}

	if config.Network.Enabled {
		t.Errorf("VIOLATION: .antigravity/profiles/base.yaml 'network.enabled' must be false, got true")
	} else {
		t.Log("PASS: Base profile explicitly disables network access.")
	}
}

// TestRuntimeEgressCheck attempts to detect if the environment allows egress.
// This test does NOT fail on success (because developers have internet),
// but it logs the status for audit purposes.
// In a strict CI environment, this test could be configured to fail if egress works.
func TestRuntimeEgressCheck(t *testing.T) {
	host := "8.8.8.8:53" // Google DNS
	timeout := 500 * time.Millisecond

	conn, err := net.DialTimeout("tcp", host, timeout)
	if err == nil {
		conn.Close()
		t.Logf("WARNING: Runtime environment ALLOWS egress to %s. (This is expected in dev, but should be blocked in strict CI)", host)
	} else {
		t.Logf("PASS: Runtime environment BLOCKS egress to %s: %v", host, err)
	}
}

func findRoot(t *testing.T, start string) string {
	dir := start
	for {
		if _, err := os.Stat(filepath.Join(dir, ".antigravity")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("Could not find repository root (looking for .antigravity)")
		}
		// Special case for when start is already root (common in some CI)
		if dir == "/" {
			break
		}
		dir = parent
	}
	return ""
}
