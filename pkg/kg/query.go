package kg

import (
	"fmt"
	"sort"
	"strings"
)

// Query provides methods for querying the knowledge graph
type Query struct {
	kg *KnowledgeGraph
}

// NewQuery creates a new query interface for a knowledge graph
func NewQuery(kg *KnowledgeGraph) *Query {
	return &Query{kg: kg}
}

// FindNodeByID finds a node by its exact ID
func (q *Query) FindNodeByID(id string) *Node {
	for i := range q.kg.Nodes {
		if q.kg.Nodes[i].ID == id {
			return &q.kg.Nodes[i]
		}
	}
	return nil
}

// FindNodesByName finds all nodes matching a name (fuzzy search)
func (q *Query) FindNodesByName(name string) []Node {
	matches := []Node{}
	nameLower := strings.ToLower(name)

	for _, node := range q.kg.Nodes {
		// Check if node ID contains the name
		if strings.Contains(strings.ToLower(node.ID), nameLower) {
			matches = append(matches, node)
			continue
		}

		// Check if node properties contain the name
		if nameStr, ok := node.Properties["name"].(string); ok {
			if strings.Contains(strings.ToLower(nameStr), nameLower) {
				matches = append(matches, node)
				continue
			}
		}

		if fqnStr, ok := node.Properties["fqn"].(string); ok {
			if strings.Contains(strings.ToLower(fqnStr), nameLower) {
				matches = append(matches, node)
				continue
			}
		}
	}

	return matches
}

// GetDependencies returns all nodes that the given node depends on (outgoing edges)
func (q *Query) GetDependencies(nodeID string) []Node {
	deps := []Node{}
	depsMap := make(map[string]bool)

	for _, edge := range q.kg.Edges {
		if edge.From == nodeID {
			if !depsMap[edge.To] {
				if node := q.FindNodeByID(edge.To); node != nil {
					deps = append(deps, *node)
					depsMap[edge.To] = true
				}
			}
		}
	}

	// Sort by ID for deterministic output
	sort.Slice(deps, func(i, j int) bool {
		return deps[i].ID < deps[j].ID
	})

	return deps
}

// GetReverseDependencies returns all nodes that depend on the given node (incoming edges)
func (q *Query) GetReverseDependencies(nodeID string) []Node {
	rdeps := []Node{}
	rdepsMap := make(map[string]bool)

	for _, edge := range q.kg.Edges {
		if edge.To == nodeID {
			if !rdepsMap[edge.From] {
				if node := q.FindNodeByID(edge.From); node != nil {
					rdeps = append(rdeps, *node)
					rdepsMap[edge.From] = true
				}
			}
		}
	}

	// Sort by ID for deterministic output
	sort.Slice(rdeps, func(i, j int) bool {
		return rdeps[i].ID < rdeps[j].ID
	})

	return rdeps
}

// GetEdges returns all edges from or to a given node
func (q *Query) GetEdges(nodeID string) []Edge {
	edges := []Edge{}

	for _, edge := range q.kg.Edges {
		if edge.From == nodeID || edge.To == nodeID {
			edges = append(edges, edge)
		}
	}

	return edges
}

// FormatNodeSummary returns a human-readable summary of a node
func FormatNodeSummary(node Node) string {
	var parts []string
	parts = append(parts, fmt.Sprintf("[%s]", node.Type))
	parts = append(parts, node.ID)

	if name, ok := node.Properties["name"].(string); ok && name != "" {
		parts = append(parts, fmt.Sprintf("name=%s", name))
	}

	if fqn, ok := node.Properties["fqn"].(string); ok && fqn != "" {
		parts = append(parts, fmt.Sprintf("fqn=%s", fqn))
	}

	return strings.Join(parts, " ")
}
