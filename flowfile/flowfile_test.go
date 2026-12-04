package flowfile_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/ben-coeppicus/bubbleflow/engine"
	"github.com/ben-coeppicus/bubbleflow/internal/flowfile"
	"github.com/ben-coeppicus/bubbleflow/model"
)

func TestParseReadsANodeAndAnEdge(t *testing.T) {
	const src = `{
  "nodes": [
    {
      "id": "build",
      "type": "service",
      "label": "Build",
      "position": {"x": 26, "y": 0},
      "width": 20,
      "height": 3
    },
    {
      "id": "deploy",
      "label": "Deploy",
      "position": {"x": 52, "y": 0}
    }
  ],
  "edges": [
    {"id": "build-deploy", "source": "build", "target": "deploy"}
  ]
}`

	f, err := flowfile.Parse(strings.NewReader(src))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	if len(f.Nodes) != 2 {
		t.Fatalf("got %d nodes, want 2", len(f.Nodes))
	}
	if len(f.Edges) != 1 {
		t.Fatalf("got %d edges, want 1", len(f.Edges))
	}

	build := f.Nodes[0]
	if build.ID != "build" || build.Type != "service" || build.Label != "Build" {
		t.Errorf("node = %+v, want build/service/Build", build)
	}
	if build.Position.X != 26 || build.Position.Y != 0 {
		t.Errorf("position = %+v, want (26, 0)", build.Position)
	}
	if build.Width != 20 || build.Height != 3 {
		t.Errorf("size = %vx%v, want 20x3", build.Width, build.Height)
	}
}

func TestParseRejectsAnUnknownField(t *testing.T) {
	const src = `{"nodes": [], "edges": [], "nope": 1}`

	if _, err := flowfile.Parse(strings.NewReader(src)); err == nil {
		t.Error("an unknown field should be rejected")
	}
}

func TestValidateRejectsABrokenGraph(t *testing.T) {
	tests := []struct {
		name string
		file flowfile.File
	}{
		{
			name: "a node with no id",
			file: flowfile.File{Nodes: []flowfile.Node{{}}},
		},
		{
			name: "duplicate node ids",
			file: flowfile.File{Nodes: []flowfile.Node{{ID: "a"}, {ID: "a"}}},
		},
		{
			name: "an edge with no id",
			file: flowfile.File{
				Nodes: []flowfile.Node{{ID: "a"}},
				Edges: []flowfile.Edge{{Source: "a", Target: "a"}},
			},
		},
		{
			name: "an edge with an unknown source",
			file: flowfile.File{
				Nodes: []flowfile.Node{{ID: "a"}},
				Edges: []flowfile.Edge{{ID: "e", Source: "nope", Target: "a"}},
			},
		},
		{
			name: "an edge with an unknown target",
			file: flowfile.File{
				Nodes: []flowfile.Node{{ID: "a"}},
				Edges: []flowfile.Edge{{ID: "e", Source: "a", Target: "nope"}},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.file.Validate(); err == nil {
				t.Error("the file should have been rejected")
			}
		})
	}
}

func TestApplyLoadsTheFileIntoAStore(t *testing.T) {
	f := flowfile.File{
		Nodes: []flowfile.Node{
			{ID: "a", Label: "A", Position: flowfile.Position{X: 1, Y: 2}},
			{ID: "b", Label: "B", Position: flowfile.Position{X: 3, Y: 4}},
		},
		Edges: []flowfile.Edge{{ID: "a-b", Source: "a", Target: "b"}},
	}

	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	if err := f.Apply(store); err != nil {
		t.Fatalf("Apply: %v", err)
	}

	if got := len(store.Nodes()); got != 2 {
		t.Errorf("got %d nodes, want 2", got)
	}
	if got := len(store.Edges()); got != 1 {
		t.Errorf("got %d edges, want 1", got)
	}

	node, ok := store.Node("a")
	if !ok {
		t.Fatal("node a is missing")
	}
	if node.Position.X != 1 || node.Position.Y != 2 {
		t.Errorf("position = %+v, want (1, 2)", node.Position)
	}
}

func TestRoundTrip(t *testing.T) {
	original := flowfile.File{
		Nodes: []flowfile.Node{
			{ID: "a", Type: "input", Label: "A", Position: flowfile.Position{X: 1, Y: 2}, Width: 20, Height: 3},
			{ID: "b", Label: "B", Position: flowfile.Position{X: 3, Y: 4}, ParentID: "a"},
		},
		Edges: []flowfile.Edge{{ID: "a-b", Source: "a", Target: "b", Label: "→"}},
	}

	var buf bytes.Buffer
	if err := flowfile.Write(&buf, original); err != nil {
		t.Fatalf("Write: %v", err)
	}

	parsed, err := flowfile.Parse(&buf)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	if len(parsed.Nodes) != len(original.Nodes) || len(parsed.Edges) != len(original.Edges) {
		t.Fatalf("round trip changed the shape: %+v", parsed)
	}

	if parsed.Nodes[1].ParentID != "a" {
		t.Errorf("parent id = %q, want %q", parsed.Nodes[1].ParentID, "a")
	}
	if parsed.Edges[0].Label != "→" {
		t.Errorf("edge label = %q, want %q", parsed.Edges[0].Label, "→")
	}
}

func TestFromSnapshot(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}

	a := model.NewNode("a", model.Point{X: 1, Y: 2}, "A")
	b := model.NewNode("b", model.Point{X: 3, Y: 4}, "B")
	if err := store.SetNodes([]model.Node{a, b}); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}
	if err := store.SetEdges([]model.Edge{model.NewEdge("a-b", "a", "b")}); err != nil {
		t.Fatalf("SetEdges: %v", err)
	}

	f := flowfile.FromSnapshot(store.Snapshot())
	if len(f.Nodes) != 2 || len(f.Edges) != 1 {
		t.Fatalf("file = %+v, want two nodes and one edge", f)
	}
	if f.Nodes[0].Label != "A" {
		t.Errorf("label = %q, want %q", f.Nodes[0].Label, "A")
	}
}
