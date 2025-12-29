package blast

import (
	"testing"

	"github.com/oculus-project/oculus/pkg/kg"
)

func TestComputeForwardBlast_Linear(t *testing.T) {
	// Create simple A→B→C chain
	kgraph := kg.NewKnowledgeGraph("/test")
	kgraph.AddNode(kg.Node{ID: "A", Type: kg.NodeTypeModule, Properties: map[string]interface{}{}})
	kgraph.AddNode(kg.Node{ID: "B", Type: kg.NodeTypeModule, Properties: map[string]interface{}{}})
	kgraph.AddNode(kg.Node{ID: "C", Type: kg.NodeTypeModule, Properties: map[string]interface{}{}})
	kgraph.Edges = append(kgraph.Edges, kg.Edge{From: "A", To: "B", Type: kg.EdgeTypeImports})
	kgraph.Edges = append(kgraph.Edges, kg.Edge{From: "B", To: "C", Type: kg.EdgeTypeImports})

	br, err := ComputeForwardBlast(kgraph, "A", 5)
	if err != nil {
		t.Fatalf("failed to compute blast: %v", err)
	}

	// Should impact B (distance 1) and C (distance 2)
	if br.TotalImpacted != 2 {
		t.Errorf("expected 2 impacted nodes, got %d", br.TotalImpacted)
	}

	if len(br.ImpactedNodes) != 2 {
		t.Fatalf("expected 2 impacted nodes in list, got %d", len(br.ImpactedNodes))
	}

	// Check B (distance 1)
	if br.ImpactedNodes[0].ID != "B" {
		t.Errorf("expected first impacted to be B, got %s", br.ImpactedNodes[0].ID)
	}
	if br.ImpactedNodes[0].Distance != 1 {
		t.Errorf("expected distance 1 for B, got %d", br.ImpactedNodes[0].Distance)
	}

	// Check C (distance 2)
	if br.ImpactedNodes[1].ID != "C" {
		t.Errorf("expected second impacted to be C, got %s", br.ImpactedNodes[1].ID)
	}
	if br.ImpactedNodes[1].Distance != 2 {
		t.Errorf("expected distance 2 for C, got %d", br.ImpactedNodes[1].Distance)
	}
}

func TestComputeBackwardBlast_Linear(t *testing.T) {
	// Create simple A→B→C chain, query from C perspective
	kgraph := kg.NewKnowledgeGraph("/test")
	kgraph.AddNode(kg.Node{ID: "A", Type: kg.NodeTypeModule, Properties: map[string]interface{}{}})
	kgraph.AddNode(kg.Node{ID: "B", Type: kg.NodeTypeModule, Properties: map[string]interface{}{}})
	kgraph.AddNode(kg.Node{ID: "C", Type: kg.NodeTypeModule, Properties: map[string]interface{}{}})
	kgraph.Edges = append(kgraph.Edges, kg.Edge{From: "A", To: "B", Type: kg.EdgeTypeImports})
	kgraph.Edges = append(kgraph.Edges, kg.Edge{From: "B", To: "C", Type: kg.EdgeTypeImports})

	br, err := ComputeBackwardBlast(kgraph, "C", 5)
	if err != nil {
		t.Fatalf("failed to compute blast: %v", err)
	}

	// Should find B (distance 1) and A (distance 2) as dependencies
	if br.TotalImpacted != 2 {
		t.Errorf("expected 2 impacted nodes, got %d", br.TotalImpacted)
	}

	// Check sorted by distance
	if br.ImpactedNodes[0].Distance != 1 || br.ImpactedNodes[1].Distance != 2 {
		t.Error("impacted nodes not sorted by distance")
	}
}

func TestComputeForwardBlast_Diamond(t *testing.T) {
	// Create diamond: A→B, A→C, B→D, C→D
	kgraph := kg.NewKnowledgeGraph("/test")
	kgraph.AddNode(kg.Node{ID: "A", Type: kg.NodeTypeModule, Properties: map[string]interface{}{}})
	kgraph.AddNode(kg.Node{ID: "B", Type: kg.NodeTypeModule, Properties: map[string]interface{}{}})
	kgraph.AddNode(kg.Node{ID: "C", Type: kg.NodeTypeModule, Properties: map[string]interface{}{}})
	kgraph.AddNode(kg.Node{ID: "D", Type: kg.NodeTypeModule, Properties: map[string]interface{}{}})
	kgraph.Edges = append(kgraph.Edges,
		kg.Edge{From: "A", To: "B", Type: kg.EdgeTypeImports},
		kg.Edge{From: "A", To: "C", Type: kg.EdgeTypeImports},
		kg.Edge{From: "B", To: "D", Type: kg.EdgeTypeImports},
		kg.Edge{From: "C", To: "D", Type: kg.EdgeTypeImports},
	)

	br, err := ComputeForwardBlast(kgraph, "A", 5)
	if err != nil {
		t.Fatalf("failed to compute blast: %v", err)
	}

	// Should impact B, C (distance 1) and D (distance 2)
	// D visited only once despite two paths
	if br.TotalImpacted != 3 {
		t.Errorf("expected 3 impacted nodes, got %d", br.TotalImpacted)
	}
}

func TestComputeForwardBlast_MaxDepth(t *testing.T) {
	// Create A→B→C→D chain, limit depth to 2
	kgraph := kg.NewKnowledgeGraph("/test")
	kgraph.AddNode(kg.Node{ID: "A", Type: kg.NodeTypeModule, Properties: map[string]interface{}{}})
	kgraph.AddNode(kg.Node{ID: "B", Type: kg.NodeTypeModule, Properties: map[string]interface{}{}})
	kgraph.AddNode(kg.Node{ID: "C", Type: kg.NodeTypeModule, Properties: map[string]interface{}{}})
	kgraph.AddNode(kg.Node{ID: "D", Type: kg.NodeTypeModule, Properties: map[string]interface{}{}})
	kgraph.Edges = append(kgraph.Edges,
		kg.Edge{From: "A", To: "B", Type: kg.EdgeTypeImports},
		kg.Edge{From: "B", To: "C", Type: kg.EdgeTypeImports},
		kg.Edge{From: "C", To: "D", Type: kg.EdgeTypeImports},
	)

	br, err := ComputeForwardBlast(kgraph, "A", 2)
	if err != nil {
		t.Fatalf("failed to compute blast: %v", err)
	}

	// Should only reach B and C (depths 1 and 2), not D (depth 3)
	if br.TotalImpacted != 2 {
		t.Errorf("expected 2 impacted nodes (depth limited), got %d", br.TotalImpacted)
	}
}

func TestComputeBlast_NonExistentTarget(t *testing.T) {
	kgraph := kg.NewKnowledgeGraph("/test")
	kgraph.AddNode(kg.Node{ID: "A", Type: kg.NodeTypeModule, Properties: map[string]interface{}{}})

	_, err := ComputeForwardBlast(kgraph, "NonExistent", 5)
	if err == nil {
		t.Error("expected error for non-existent target, got nil")
	}
}

func TestComputeBlast_EmptyGraph(t *testing.T) {
	kgraph := kg.NewKnowledgeGraph("/test")
	kgraph.AddNode(kg.Node{ID: "A", Type: kg.NodeTypeModule, Properties: map[string]interface{}{}})

	br, err := ComputeForwardBlast(kgraph, "A", 5)
	if err != nil {
		t.Fatalf("failed to compute blast: %v", err)
	}

	// No edges, so no impact
	if br.TotalImpacted != 0 {
		t.Errorf("expected 0 impacted nodes for isolated node, got %d", br.TotalImpacted)
	}
}
