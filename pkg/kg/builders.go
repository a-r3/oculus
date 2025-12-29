package kg

import (
	"fmt"
)

// NewModuleNode creates a new MODULE node
func NewModuleNode(path, name, language string) Node {
	return Node{
		ID:   fmt.Sprintf("module:%s", path),
		Type: NodeTypeModule,
		Properties: map[string]interface{}{
			"path":     path,
			"name":     name,
			"language": language,
		},
	}
}

// NewFileNode creates a new FILE node
func NewFileNode(path, sha256, language string, sizeBytes int64) Node {
	return Node{
		ID:   fmt.Sprintf("file:%s", path),
		Type: NodeTypeFile,
		Properties: map[string]interface{}{
			"path":       path,
			"sha256":     sha256,
			"language":   language,
			"size_bytes": sizeBytes,
		},
	}
}

// NewClassNode creates a new CLASS node
func NewClassNode(filePath, className, fileID string, lineStart, lineEnd int) Node {
	return Node{
		ID:   fmt.Sprintf("class:%s::%s", filePath, className),
		Type: NodeTypeClass,
		Properties: map[string]interface{}{
			"name":       className,
			"file_id":    fileID,
			"line_start": lineStart,
			"line_end":   lineEnd,
		},
	}
}

// NewFunctionNode creates a new FUNCTION node
func NewFunctionNode(filePath, functionName, fqn, fileID string, lineStart, lineEnd int) Node {
	return Node{
		ID:   fmt.Sprintf("function:%s::%s", filePath, fqn),
		Type: NodeTypeFunction,
		Properties: map[string]interface{}{
			"name":       functionName,
			"fqn":        fqn,
			"file_id":    fileID,
			"line_start": lineStart,
			"line_end":   lineEnd,
		},
	}
}

// NewImportsEdge creates a new IMPORTS edge
func NewImportsEdge(fromID, toID string) Edge {
	return Edge{
		From: fromID,
		To:   toID,
		Type: EdgeTypeImports,
	}
}

// NewCallsEdge creates a new CALLS edge
func NewCallsEdge(fromID, toID string, callCount int) Edge {
	props := make(map[string]interface{})
	if callCount > 0 {
		props["call_count"] = callCount
	}

	return Edge{
		From:       fromID,
		To:         toID,
		Type:       EdgeTypeCalls,
		Properties: props,
	}
}

// NewInheritsEdge creates a new INHERITS edge
func NewInheritsEdge(fromID, toID string) Edge {
	return Edge{
		From: fromID,
		To:   toID,
		Type: EdgeTypeInherits,
	}
}
