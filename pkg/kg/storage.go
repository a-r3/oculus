package kg

import (
	"encoding/json"
	"fmt"
	"sort"
)

// NodeType represents the type of a KG node
type NodeType string

const (
	NodeTypeModule   NodeType = "MODULE"
	NodeTypeFile     NodeType = "FILE"
	NodeTypeClass    NodeType = "CLASS"
	NodeTypeFunction NodeType = "FUNCTION"
)

// EdgeType represents the type of a KG edge
type EdgeType string

const (
	EdgeTypeImports  EdgeType = "IMPORTS"
	EdgeTypeCalls    EdgeType = "CALLS"
	EdgeTypeInherits EdgeType = "INHERITS"
)

// Node represents a node in the knowledge graph
type Node struct {
	ID         string                 `json:"id"`
	Type       NodeType               `json:"type"`
	Properties map[string]interface{} `json:"properties"`
}

// Edge represents an edge in the knowledge graph
type Edge struct {
	From       string                 `json:"from"`
	To         string                 `json:"to"`
	Type       EdgeType               `json:"type"`
	Properties map[string]interface{} `json:"properties,omitempty"`
}

// KnowledgeGraph represents the complete knowledge graph
type KnowledgeGraph struct {
	SchemaVersion string `json:"schema_version"`
	RepoRoot      string `json:"repo_root"`
	Nodes         []Node `json:"nodes"`
	Edges         []Edge `json:"edges"`
}

// NewKnowledgeGraph creates a new empty knowledge graph
func NewKnowledgeGraph(repoRoot string) *KnowledgeGraph {
	return &KnowledgeGraph{
		SchemaVersion: "0.1.0",
		RepoRoot:      repoRoot,
		Nodes:         []Node{},
		Edges:         []Edge{},
	}
}

// AddNode adds a node to the knowledge graph
func (kg *KnowledgeGraph) AddNode(node Node) error {
	// Check for duplicate IDs
	for _, existing := range kg.Nodes {
		if existing.ID == node.ID {
			return fmt.Errorf("duplicate node ID: %s", node.ID)
		}
	}
	kg.Nodes = append(kg.Nodes, node)
	return nil
}

// AddEdge adds an edge to the knowledge graph
func (kg *KnowledgeGraph) AddEdge(edge Edge) error {
	// Validate edge endpoints exist
	fromExists := false
	toExists := false
	for _, node := range kg.Nodes {
		if node.ID == edge.From {
			fromExists = true
		}
		if node.ID == edge.To {
			toExists = true
		}
	}

	if !fromExists {
		return fmt.Errorf("edge from node does not exist: %s", edge.From)
	}
	if !toExists {
		return fmt.Errorf("edge to node does not exist: %s", edge.To)
	}

	kg.Edges = append(kg.Edges, edge)
	return nil
}

// Sort sorts nodes and edges for deterministic output
func (kg *KnowledgeGraph) Sort() {
	// Sort nodes by ID (lexicographic)
	sort.Slice(kg.Nodes, func(i, j int) bool {
		return kg.Nodes[i].ID < kg.Nodes[j].ID
	})

	// Sort edges by (from, to, type) tuple
	sort.Slice(kg.Edges, func(i, j int) bool {
		if kg.Edges[i].From != kg.Edges[j].From {
			return kg.Edges[i].From < kg.Edges[j].From
		}
		if kg.Edges[i].To != kg.Edges[j].To {
			return kg.Edges[i].To < kg.Edges[j].To
		}
		return kg.Edges[i].Type < kg.Edges[j].Type
	})
}

// MarshalJSON implements custom JSON marshaling with sorted keys
func (kg *KnowledgeGraph) MarshalJSON() ([]byte, error) {
	// Ensure sorted before marshaling
	kg.Sort()

	// Use an ordered map representation
	type Alias KnowledgeGraph
	return json.Marshal(&struct {
		*Alias
	}{
		Alias: (*Alias)(kg),
	})
}

// Validate performs invariant checks on the knowledge graph
func (kg *KnowledgeGraph) Validate() error {
	// Check for duplicate node IDs
	seen := make(map[string]bool)
	for _, node := range kg.Nodes {
		if seen[node.ID] {
			return fmt.Errorf("duplicate node ID: %s", node.ID)
		}
		seen[node.ID] = true
	}

	// Check referential integrity of edges
	for _, edge := range kg.Edges {
		// For IMPORTS edges, allow references to external modules
		if edge.Type == EdgeTypeImports {
			// Only check 'from' node exists (may import external packages)
			if !seen[edge.From] {
				return fmt.Errorf("edge references non-existent from node: %s", edge.From)
			}
			continue
		}

		// For other edges, enforce full referential integrity

		if !seen[edge.From] {
			return fmt.Errorf("edge references non-existent from node: %s", edge.From)
		}
		if !seen[edge.To] {
			return fmt.Errorf("edge references non-existent to node: %s", edge.To)
		}
	}

	return nil
}

// ToJSON serializes the knowledge graph to canonical JSON
func (kg *KnowledgeGraph) ToJSON() ([]byte, error) {
	kg.Sort()

	if err := kg.Validate(); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	// Use MarshalIndent for readable output with sorted keys
	data, err := json.MarshalIndent(kg, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal JSON: %w", err)
	}

	return data, nil
}

// FromJSON deserializes a knowledge graph from JSON
func FromJSON(data []byte) (*KnowledgeGraph, error) {
	var kg KnowledgeGraph
	if err := json.Unmarshal(data, &kg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal JSON: %w", err)
	}

	if err := kg.Validate(); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	return &kg, nil
}
