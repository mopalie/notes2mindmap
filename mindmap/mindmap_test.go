package mindmap

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestParseMarkdownHierarchy(t *testing.T) {
	src := `# Q4 Product Sync

## Knowledge Capture
- Import chat snippets
  - Preserve workspace ACL
  - Deduplicate links
- Extract entities

## Mind Map View
1. Generate initial branches
2. Allow human edits
`
	root := ParseMarkdown(src, "Fallback")
	if root.Label != "Q4 Product Sync" {
		t.Fatalf("expected root label from H1, got %q", root.Label)
	}
	if len(root.Children) != 2 {
		t.Fatalf("expected 2 sections, got %d", len(root.Children))
	}
	capNode := root.Children[0]
	if capNode.ID != "n0-1" || len(capNode.Children) != 2 {
		t.Fatalf("unexpected first section: %+v", capNode)
	}
	if len(capNode.Children[0].Children) != 2 {
		t.Fatalf("expected 2 nested bullets under first bullet, got %d", len(capNode.Children[0].Children))
	}
	if capNode.Children[0].Children[1].ID != "n0-1-1-2" {
		t.Fatalf("unexpected deterministic nested ID: %q", capNode.Children[0].Children[1].ID)
	}
}

func TestRenderMermaidEscapesSpecialChars(t *testing.T) {
	root := &Node{
		Label: "Team Sync (Draft)",
		Children: []*Node{
			{Label: `Review "API" contract`},
		},
	}
	out := RenderMermaid(root)
	if !strings.Contains(out, "root((Team Sync [Draft]))") {
		t.Fatalf("expected escaped root in mermaid output:\n%s", out)
	}
	if !strings.Contains(out, "\"Review 'API' contract\"") {
		t.Fatalf("expected escaped child quotes in mermaid output:\n%s", out)
	}
}

func TestSynthesizeWithLLMMockServer(t *testing.T) {
	var gotAuth string
	var gotModel string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/chat/completions" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		gotAuth = r.Header.Get("Authorization")
		var req chatRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("decode request: %v", err)
		}
		gotModel = req.Model
		resp := map[string]any{
			"choices": []map[string]any{
				{
					"message": map[string]string{
						"role":    "assistant",
						"content": "```json\n{\"label\":\"Launch Plan\",\"children\":[{\"label\":\"Backend\"},{\"label\":\"Frontend\"}]}\n```",
					},
				},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()

	node, err := SynthesizeWithLLM(context.Background(), LLMConfig{
		BaseURL: srv.URL,
		APIKey:  "test-key-123",
		Model:   "grok-3-mini",
		Client:  srv.Client(),
	}, "Need backend API and frontend UI for launch.", "Launch")
	if err != nil {
		t.Fatalf("SynthesizeWithLLM returned error: %v", err)
	}
	if gotAuth != "Bearer test-key-123" || gotModel != "grok-3-mini" {
		t.Fatalf("unexpected auth/model: %q / %q", gotAuth, gotModel)
	}
	if node.Label != "Launch Plan" || len(node.Children) != 2 || node.Children[1].ID != "n0-2" {
		t.Fatalf("unexpected synthesized tree: %+v", node)
	}
}
