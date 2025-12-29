package blast

import (
	"fmt"
	"sort"

	"github.com/oculus-project/oculus/pkg/kg"
)

// Direction represents the blast radius direction
type Direction string

const (
	DirectionForward  Direction = "forward"
	DirectionBackward Direction = "backward"
)

// ImpactedNode represents a node affected by a change
type ImpactedNode struct {
	ID       string   `json:"id"`
	Distance int      `json:"distance"`
	Path     []string `json:"path,omitempty"`
}

// BlastRadius represents the computed blast radius
type BlastRadius struct {
	SchemaVersion string         `json:"schema_version"`
	TargetNodeID  string         `json:"target_node_id"`
	Direction     Direction      `json:"direction"`
	MaxDepth      int            `json:"max_depth"`
	ImpactedNodes []ImpactedNode `json:"impacted_nodes"`
	TotalImpacted int            `json:"total_impacted"`
	Truncated     bool           `json:"truncated"`
}

// ComputeForwardBlast computes the forward blast radius (what breaks if target changes)
func ComputeForwardBlast(kgraph *kg.KnowledgeGraph, targetID string, maxDepth int) (*BlastRadius, error) {
	return computeBlast(kgraph, targetID, maxDepth, DirectionForward)
}

// ComputeBackwardBlast computes the backward blast radius (what could cause target to change)
func ComputeBackwardBlast(kgraph *kg.KnowledgeGraph, targetID string, maxDepth int) (*BlastRadius, error) {
	return computeBlast(kgraph, targetID, maxDepth, DirectionBackward)
}

// computeBlast performs BFS traversal to compute blast radius
func computeBlast(kgraph *kg.KnowledgeGraph, targetID string, maxDepth int, direction Direction) (*BlastRadius, error) {
	// Verify target exists
	query := kg.NewQuery(kgraph)
	targetNode := query.FindNodeByID(targetID)
	if targetNode == nil {
		return nil, fmt.Errorf("target node not found: %s", targetID)
	}

	br := &BlastRadius{
		SchemaVersion: "0.1.0",
		TargetNodeID:  targetID,
		Direction:     direction,
		MaxDepth:      maxDepth,
		ImpactedNodes: []ImpactedNode{},
		Truncated:     false,
	}

	// BFS traversal
	visited := make(map[string]bool)
	visited[targetID] = true

	// Queue: (nodeID, distance, path)
	type queueItem struct {
		nodeID   string
		distance int
		path     []string
	}

	queue := []queueItem{{nodeID: targetID, distance: 0, path: []string{}}}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		// Skip if beyond max depth
		if current.distance >= maxDepth {
			continue
		}

		// Get edges based on direction
		var neighbors []string
		for _, edge := range kgraph.Edges {
			if direction == DirectionForward && edge.From == current.nodeID {
				neighbors = append(neighbors, edge.To)
			} else if direction == DirectionBackward && edge.To == current.nodeID {
				neighbors = append(neighbors, edge.From)
			}
		}

		// Process neighbors
		for _, neighborID := range neighbors {
			if visited[neighborID] {
				continue
			}
			visited[neighborID] = true

			// Build path
			newPath := append([]string{}, current.path...)
			edgeLabel := fmt.Sprintf("%s→%s", current.nodeID, neighborID)
			if direction == DirectionBackward {
				edgeLabel = fmt.Sprintf("%s←%s", current.nodeID, neighborID)
			}
			newPath = append(newPath, edgeLabel)

			// Add to impacted nodes
			br.ImpactedNodes = append(br.ImpactedNodes, ImpactedNode{
				ID:       neighborID,
				Distance: current.distance + 1,
				Path:     newPath,
			})

			// Add to queue for further traversal
			queue = append(queue, queueItem{
				nodeID:   neighborID,
				distance: current.distance + 1,
				path:     newPath,
			})
		}
	}

	// Sort impacted nodes by distance, then ID for determinism
	sort.Slice(br.ImpactedNodes, func(i, j int) bool {
		if br.ImpactedNodes[i].Distance != br.ImpactedNodes[j].Distance {
			return br.ImpactedNodes[i].Distance < br.ImpactedNodes[j].Distance
		}
		return br.ImpactedNodes[i].ID < br.ImpactedNodes[j].ID
	})

	br.TotalImpacted = len(br.ImpactedNodes)

	return br, nil
}
