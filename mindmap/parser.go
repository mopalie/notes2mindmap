package mindmap

import (
	"regexp"
	"strings"
)

var (
	headingRe  = regexp.MustCompile(`^(#{1,6})\s+(.+)$`)
	bulletRe   = regexp.MustCompile(`^(\s*)(?:[-*+]|\d+[.)])\s+(.+)$`)
	markdownRe = regexp.MustCompile("[*_`~]")
)

// ParseMarkdown converts Markdown or plain-text notes into a hierarchical mind map tree
// without requiring any external LLM call.
func ParseMarkdown(input string, defaultTitle string) *Node {
	if strings.TrimSpace(defaultTitle) == "" {
		defaultTitle = "Notes Mind Map"
	}
	root := &Node{Label: strings.TrimSpace(defaultTitle)}

	type stackItem struct {
		node  *Node
		level int // heading level 1..6, or 100+indent for list items
	}
	stack := []stackItem{{node: root, level: 0}}
	usedRootFromH1 := false

	lines := strings.Split(strings.ReplaceAll(input, "\r\n", "\n"), "\n")
	for _, raw := range lines {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" || strings.HasPrefix(trimmed, "```") || trimmed == "---" {
			continue
		}

		if m := headingRe.FindStringSubmatch(trimmed); m != nil {
			level := len(m[1])
			label := cleanLabel(m[2])
			if label == "" {
				continue
			}
			if level == 1 && !usedRootFromH1 && len(root.Children) == 0 {
				root.Label = label
				usedRootFromH1 = true
				stack = []stackItem{{node: root, level: 1}}
				continue
			}
			for len(stack) > 1 && stack[len(stack)-1].level >= level {
				stack = stack[:len(stack)-1]
			}
			n := &Node{Label: label}
			parent := stack[len(stack)-1].node
			parent.Children = append(parent.Children, n)
			stack = append(stack, stackItem{node: n, level: level})
			continue
		}

		if m := bulletRe.FindStringSubmatch(raw); m != nil {
			indent := countIndent(m[1])
			level := 100 + indent
			label := cleanLabel(m[2])
			if label == "" {
				continue
			}
			for len(stack) > 1 && stack[len(stack)-1].level >= level {
				stack = stack[:len(stack)-1]
			}
			n := &Node{Label: label}
			parent := stack[len(stack)-1].node
			parent.Children = append(parent.Children, n)
			stack = append(stack, stackItem{node: n, level: level})
			continue
		}

		// Plain paragraph line attaches under the current heading (not under a bullet leaf).
		for len(stack) > 1 && stack[len(stack)-1].level >= 100 {
			stack = stack[:len(stack)-1]
		}
		label := cleanLabel(trimmed)
		if label != "" {
			parent := stack[len(stack)-1].node
			parent.Children = append(parent.Children, &Node{Label: label})
		}
	}

	AssignIDs(root)
	return root
}

func countIndent(ws string) int {
	n := 0
	for _, r := range ws {
		if r == '\t' {
			n += 2
		} else {
			n++
		}
	}
	return n
}

func cleanLabel(s string) string {
	s = strings.TrimSpace(s)
	s = markdownRe.ReplaceAllString(s, "")
	return strings.TrimSpace(s)
}
