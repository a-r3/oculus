package kg

import (
	"encoding/json"
	"testing"
)

func TestNewKnowledgeGraph(t *testing.T) {
	kg := NewKnowledgeGraph("/test/repo")

	if kg.SchemaVersion != "0.1.0" {
		t.Errorf("expected schema version 0.1.0, got %s", kg.SchemaVersion)
	}

	if kg.RepoRoot != "/test/repo" {
		t.Errorf("expected repo root /test/repo, got %s", kg.RepoRoot)
	}

	if len(kg.Nodes) != 0 {
		t.Errorf("expected empty nodes, got %d", len(kg.Nodes))
	}

	if len(kg.Edges) != 0 {
		t.Errorf("expected empty edges, got %d", len(kg.Edges))
	}
}

func TestAddNode(t *testing.T) {
	kg := NewKnowledgeGraph("/test/repo")

	node := Node{
		ID:   "module:main",
		Type: NodeTypeModule,
		Properties: map[string]interface{}{
			"path":     "main.go",
			"name":     "main",
			"language": "go",
		},
	}

	err := kg.AddNode(node)
	if err != nil {
		t.Fatalf("failed to add node: %v", err)
	}

	if len(kg.Nodes) != 1 {
		t.Errorf("expected 1 node, got %d", len(kg.Nodes))
	}

	// Test duplicate ID detection
	err = kg.AddNode(node)
	if err == nil {
		t.Error("expected error for duplicate node ID, got nil")
	}
}

func TestAddEdge(t *testing.T) {
	kg := NewKnowledgeGraph("/test/repo")

	node1 := Node{ID: "module:main", Type: NodeTypeModule, Properties: map[string]interface{}{}}
	node2 := Node{ID: "module:utils", Type: NodeTypeModule, Properties: map[string]interface{}{}}

	kg.AddNode(node1)
	kg.AddNode(node2)

	edge := Edge{
		From: "module:main",
		To:   "module:utils",
		Type: EdgeTypeImports,
	}

	err := kg.AddEdge(edge)
	if err != nil {
		t.Fatalf("failed to add edge: %v", err)
	}

	if len(kg.Edges) != 1 {
		t.Errorf("expected 1 edge, got %d", len(kg.Edges))
	}
}

func TestAddEdgeReferentialIntegrity(t *testing.T) {
	kg := NewKnowledgeGraph("/test/repo")

	edge := Edge{
		From: "module:nonexistent",
		To:   "module:also-nonexistent",
		Type: EdgeTypeImports,
	}

	err := kg.AddEdge(edge)
	if err == nil {
		t.Error("expected error for edge with non-existent nodes, got nil")
	}
}

func TestSort(t *testing.T) {
	kg := NewKnowledgeGraph("/test/repo")

	// Add nodes in reverse order
	kg.AddNode(Node{ID: "module:zebra", Type: NodeTypeModule, Properties: map[string]interface{}{}})
	kg.AddNode(Node{ID: "module:alpha", Type: NodeTypeModule, Properties: map[string]interface{}{}})
	kg.AddNode(Node{ID: "module:beta", Type: NodeTypeModule, Properties: map[string]interface{}{}})

	// Add edges in random order
	kg.AddEdge(Edge{From: "module:beta", To: "module:zebra", Type: EdgeTypeImports})
	kg.AddEdge(Edge{From: "module:alpha", To: "module:beta", Type: EdgeTypeImports})

	kg.Sort()

	// Check nodes are sorted by ID
	if kg.Nodes[0].ID != "module:alpha" {
		t.Errorf("expected first node to be module:alpha, got %s", kg.Nodes[0].ID)
	}
	if kg.Nodes[1].ID != "module:beta" {
		t.Errorf("expected second node to be module:beta, got %s", kg.Nodes[1].ID)
	}
	if kg.Nodes[2].ID != "module:zebra" {
		t.Errorf("expected third node to be module:zebra, got %s", kg.Nodes[2].ID)
	}

	// Check edges are sorted by (from, to, type)
	if kg.Edges[0].From != "module:alpha" {
		t.Errorf("expected first edge from module:alpha, got %s", kg.Edges[0].From)
	}
	if kg.Edges[1].From != "module:beta" {
		t.Errorf("expected second edge from module:beta, got %s", kg.Edges[1].From)
	}
}

func TestValidate(t *testing.T) {
	kg := NewKnowledgeGraph("/test/repo")

	kg.AddNode(Node{ID: "module:main", Type: NodeTypeModule, Properties: map[string]interface{}{}})
	kg.AddNode(Node{ID: "module:utils", Type: NodeTypeModule, Properties: map[string]interface{}{}})
	kg.AddEdge(Edge{From: "module:main", To: "module:utils", Type: EdgeTypeImports})

	err := kg.Validate()
	if err != nil {
		t.Errorf("expected validation to pass, got error: %v", err)
	}
}

func TestToJSONDeterministic(t *testing.T) {
	// Create two KGs with same data added in different order
	kg1 := NewKnowledgeGraph("/test/repo")
	kg1.AddNode(Node{ID: "module:zebra", Type: NodeTypeModule, Properties: map[string]interface{}{}})
	kg1.AddNode(Node{ID: "module:alpha", Type: NodeTypeModule, Properties: map[string]interface{}{}})

	kg2 := NewKnowledgeGraph("/test/repo")
	kg2.AddNode(Node{ID: "module:alpha", Type: NodeTypeModule, Properties: map[string]interface{}{}})
	kg2.AddNode(Node{ID: "module:zebra", Type: NodeTypeModule, Properties: map[string]interface{}{}})

	json1, err1 := kg1.ToJSON()
	json2, err2 := kg2.ToJSON()

	if err1 != nil || err2 != nil {
		t.Fatalf("failed to serialize: %v, %v", err1, err2)
	}

	if string(json1) != string(json2) {
		t.Error("expected identical JSON output for same data")
		t.Logf("JSON1: %s", string(json1))
		t.Logf("JSON2: %s", string(json2))
	}
}

func TestFromJSON(t *testing.T) {
	original := NewKnowledgeGraph("/test/repo")
	original.AddNode(Node{ID: "module:main", Type: NodeTypeModule, Properties: map[string]interface{}{"path": "main.go"}})
	original.AddNode(Node{ID: "module:utils", Type: NodeTypeModule, Properties: map[string]interface{}{"path": "utils.go"}})
	original.AddEdge(Edge{From: "module:main", To: "module:utils", Type: EdgeTypeImports})

	data, err := original.ToJSON()
	if err != nil {
		t.Fatalf("failed to serialize: %v", err)
	}

	loaded, err := FromJSON(data)
	if err != nil {
		t.Fatalf("failed to deserialize: %v", err)
	}

	if loaded.SchemaVersion != original.SchemaVersion {
		t.Errorf("schema version mismatch: %s != %s", loaded.SchemaVersion, original.SchemaVersion)
	}

	if len(loaded.Nodes) != len(original.Nodes) {
		t.Errorf("node count mismatch: %d != %d", len(loaded.Nodes), len(original.Nodes))
	}

	if len(loaded.Edges) != len(original.Edges) {
		t.Errorf("edge count mismatch: %d != %d", len(loaded.Edges), len(original.Edges))
	}
}

func TestJSONFormat(t *testing.T) {
	kg := NewKnowledgeGraph("/test/repo")
	kg.AddNode(Node{
		ID:   "module:main",
		Type: NodeTypeModule,
		Properties: map[string]interface{}{
			"name": "main",
			"path": "main.go",
		},
	})

	data, err := kg.ToJSON()
	if err != nil {
		t.Fatalf("failed to serialize: %v", err)
	}

	// Parse back to verify it's valid JSON
	var result map[string]interface{}
	err = json.Unmarshal(data, &result)
	if err != nil {
		t.Fatalf("generated invalid JSON: %v", err)
	}

	// Verify top-level keys
	if result["schema_version"] != "0.1.0" {
		t.Errorf("unexpected schema_version in JSON")
	}

	if result["repo_root"] != "/test/repo" {
		t.Errorf("unexpected repo_root in JSON")
	}
}
