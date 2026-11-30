package core

import (
	"bytes"
	"strings"
	"testing"
)

func TestWriteText(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}

	build := NewNode("build", Point{X: 0, Y: 0}, "Build")
	build.Type = "service"
	deploy := NewNode("deploy", Point{X: 10, Y: 0}, "Deploy")
	deploy.Type = "service"

	if err := store.SetNodes([]Node{build, deploy}); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}
	if err := store.SetEdges([]Edge{NewEdge("e", "build", "deploy")}); err != nil {
		t.Fatalf("SetEdges: %v", err)
	}

	var out bytes.Buffer
	if err := WriteText(&out, store.Snapshot()); err != nil {
		t.Fatalf("WriteText: %v", err)
	}

	text := out.String()
	for _, want := range []string{"▸ Build [service]", "▸ Deploy [service]", "edges: Build → Deploy"} {
		if !strings.Contains(text, want) {
			t.Errorf("the export does not contain %q:\n%s", want, text)
		}
	}
}

func TestWriteTextIsDeterministic(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}

	// The nodes are added in one order and read back in another, so that
	// the export has to sort rather than rely on the insertion order.
	_ = store.SetNodes([]Node{
		NewNode("zebra", Point{}, "Zebra"),
		NewNode("apple", Point{}, "Apple"),
	})

	var first, second bytes.Buffer
	_ = WriteText(&first, store.Snapshot())
	_ = WriteText(&second, store.Snapshot())

	if first.String() != second.String() {
		t.Errorf("two exports differ:\n%s\n---\n%s", first.String(), second.String())
	}

	if strings.Index(first.String(), "Apple") > strings.Index(first.String(), "Zebra") {
		t.Errorf("the export is not sorted:\n%s", first.String())
	}
}

func TestWriteTextNestsChildren(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}

	group := NewNode("group", Point{}, "Group")
	child := NewNode("child", Point{}, "Child")
	child.ParentID = "group"

	if err := store.SetNodes([]Node{group, child}); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}

	var out bytes.Buffer
	_ = WriteText(&out, store.Snapshot())

	lines := strings.Split(strings.TrimRight(out.String(), "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 lines, got %d:\n%s", len(lines), out.String())
	}
	if !strings.HasPrefix(lines[0], "▸ Group") {
		t.Errorf("the parent is not first: %q", lines[0])
	}
	if !strings.HasPrefix(lines[1], "  ▸ Child") {
		t.Errorf("the child is not indented: %q", lines[1])
	}
}

func TestWriteTextOfAnEmptyGraph(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}

	var out bytes.Buffer
	if err := WriteText(&out, store.Snapshot()); err != nil {
		t.Fatalf("WriteText: %v", err)
	}
	if out.Len() != 0 {
		t.Errorf("expected nothing, got %q", out.String())
	}
}
