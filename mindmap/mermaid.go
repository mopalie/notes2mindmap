package mindmap

import (
	"fmt"
	"strings"
)

// RenderMermaid renders a mind map tree as a Mermaid mindmap diagram.
func RenderMermaid(root *Node) string {
	if root == nil {
		return "mindmap\n  root((Empty))\n"
	}
	var sb strings.Builder
	sb.WriteString("mindmap\n")
	sb.WriteString(fmt.Sprintf("  root((%s))\n", escapeMermaid(root.Label)))
	for _, child := range root.Children {
		writeMermaidNode(&sb, child, 2)
	}
	return sb.String()
}

func writeMermaidNode(sb *strings.Builder, n *Node, depth int) {
	if n == nil || strings.TrimSpace(n.Label) == "" {
		return
	}
	indent := strings.Repeat("  ", depth)
	sb.WriteString(fmt.Sprintf("%s\"%s\"\n", indent, escapeMermaid(n.Label)))
	for _, child := range n.Children {
		writeMermaidNode(sb, child, depth+1)
	}
}

func escapeMermaid(s string) string {
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\"", "'")
	s = strings.ReplaceAll(s, "(", "[")
	s = strings.ReplaceAll(s, ")", "]")
	return strings.TrimSpace(s)
}
