package model

import "testing"

// layout_test.go — the layout seam: a function from the graph to new positions.

func TestTheLayoutFuncIsALayout(t *testing.T) {
	var layout Layout = LayoutFunc(func(nodes []Node, _ []Edge) ([]Node, error) {
		out := make([]Node, len(nodes))
		copy(out, nodes)
		for i := range out {
			out[i].Position = Point{X: 1, Y: 2}
		}
		return out, nil
	})

	nodes, err := layout.Layout([]Node{NewNode("a", Point{}, "A")}, nil)
	if err != nil {
		t.Fatalf("Layout: %v", err)
	}
	if len(nodes) != 1 {
		t.Fatalf("the layout returned %d nodes, want 1", len(nodes))
	}
	if nodes[0].Position != (Point{X: 1, Y: 2}) {
		t.Errorf("the node's position = %v, want {1 2}", nodes[0].Position)
	}
}
