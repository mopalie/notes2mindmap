package mindmap

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Node represents a single node in a mind map tree.
type Node struct {
	ID       string  `json:"id"`
	Label    string  `json:"label"`
	Children []*Node `json:"children,omitempty"`
}

// AssignIDs assigns deterministic hierarchical IDs (n0, n0-1, n0-2, ...) to the tree.
func AssignIDs(root *Node) {
	if root == nil {
		return
	}
	root.ID = "n0"
	assignChildren(root)
}

func assignChildren(parent *Node) {
	for i, child := range parent.Children {
		if child == nil {
			continue
		}
		child.Label = strings.TrimSpace(child.Label)
		child.ID = fmt.Sprintf("%s-%d", parent.ID, i+1)
		assignChildren(child)
	}
}

// MarshalJSONIndent serializes a mind map tree into stable indented JSON.
func MarshalJSONIndent(root *Node) ([]byte, error) {
	if root == nil {
		return nil, fmt.Errorf("mindmap root is nil")
	}
	AssignIDs(root)
	return json.MarshalIndent(root, "", "  ")
}
