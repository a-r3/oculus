package blast

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/oculus-project/oculus/pkg/kg"
)

func TestBlastRadiusSnapshot_SimpleChainForward(t *testing.T) {
	// Load fixture
	kgraph, err := kg.LoadFromFile("testdata/fixtures/simple_chain.json")
	if err != nil {
		t.Fatalf("failed to load fixture: %v", err)
	}

	// Compute blast radius
	br, err := ComputeForwardBlast(kgraph, "A", 5)
	if err != nil {
		t.Fatalf("failed to compute blast: %v", err)
	}

	// Serialize to JSON
	jsonData, err := json.MarshalIndent(br, "", "  ")
	if err != nil {
		t.Fatalf("failed to serialize: %v", err)
	}

	// Snapshot path
	snapshotPath := "testdata/snapshots/simple_chain_forward_depth5.json"

	// Check if snapshot exists
	if _, err := os.Stat(snapshotPath); os.IsNotExist(err) {
		// Create snapshot
		os.MkdirAll(filepath.Dir(snapshotPath), 0755)
		if err := os.WriteFile(snapshotPath, jsonData, 0644); err != nil {
			t.Fatalf("failed to write snapshot: %v", err)
		}
		t.Logf("Created new snapshot: %s", snapshotPath)
		return
	}

	// Load existing snapshot
	expected, err := os.ReadFile(snapshotPath)
	if err != nil {
		t.Fatalf("failed to read snapshot: %v", err)
	}

	// Compare
	if string(jsonData) != string(expected) {
		t.Errorf("Blast radius output does not match snapshot!\nExpected:\n%s\n\nGot:\n%s", expected, jsonData)
	}
}

func TestBlastRadiusSnapshot_SimpleChainBackward(t *testing.T) {
	// Load fixture
	kgraph, err := kg.LoadFromFile("testdata/fixtures/simple_chain.json")
	if err != nil {
		t.Fatalf("failed to load fixture: %v", err)
	}

	// Compute backward blast from C
	br, err := ComputeBackwardBlast(kgraph, "C", 5)
	if err != nil {
		t.Fatalf("failed to compute blast: %v", err)
	}

	// Serialize to JSON
	jsonData, err := json.MarshalIndent(br, "", "  ")
	if err != nil {
		t.Fatalf("failed to serialize: %v", err)
	}

	// Snapshot path
	snapshotPath := "testdata/snapshots/simple_chain_backward_depth5.json"

	// Check if snapshot exists
	if _, err := os.Stat(snapshotPath); os.IsNotExist(err) {
		// Create snapshot
		os.MkdirAll(filepath.Dir(snapshotPath), 0755)
		if err := os.WriteFile(snapshotPath, jsonData, 0644); err != nil {
			t.Fatalf("failed to write snapshot: %v", err)
		}
		t.Logf("Created new snapshot: %s", snapshotPath)
		return
	}

	// Load existing snapshot
	expected, err := os.ReadFile(snapshotPath)
	if err != nil {
		t.Fatalf("failed to read snapshot: %v", err)
	}

	// Compare
	if string(jsonData) != string(expected) {
		t.Errorf("Blast radius output does not match snapshot!\nExpected:\n%s\n\nGot:\n%s", expected, jsonData)
	}
}
