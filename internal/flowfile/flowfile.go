// Package flowfile reads and writes bubbleflow's JSON flow files.
//
// A flow file is a plain description of a graph — nodes, edges and their
// positions. It is deliberately *not* a save file: it holds no viewport, no
// selection and no history, so two files that describe the same graph are
// byte-identical and diff cleanly.
//
// The format is:
//
//	{
//	  "nodes": [
//	    {
//	      "id": "build",
//	      "type": "service",
//	      "label": "Build",
//	      "position": {"x": 26, "y": 0},
//	      "width": 20,
//	      "height": 3
//	    }
//	  ],
//	  "edges": [
//	    {"id": "checkout-build", "source": "checkout", "target": "build"}
//	  ]
//	}
//
// Every field except "id", "position", "source" and "target" is optional.
package flowfile

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/ben-coeppicus/bubbleflow/engine"
	"github.com/ben-coeppicus/bubbleflow/model"
)

// File is the on-disk representation of a graph.
type File struct {
	// Nodes are the graph's nodes, in draw order.
	Nodes []Node `json:"nodes"`

	// Edges are the graph's edges.
	Edges []Edge `json:"edges"`
}

// Node is a node in a flow file.
type Node struct {
	// ID is the node's identifier. It is required and must be unique.
	ID string `json:"id"`

	// Type is the renderer key. Empty means the built-in default renderer.
	Type string `json:"type,omitempty"`

	// Label is the node's title.
	Label string `json:"label,omitempty"`

	// Position is the node's top-left corner, in flow-space cells.
	Position Position `json:"position"`

	// Width and Height are the node's size, in cells. Zero means the
	// flow's default size.
	Width  float64 `json:"width,omitempty"`
	Height float64 `json:"height,omitempty"`

	// ParentID names the group the node belongs to, if any.
	ParentID string `json:"parent,omitempty"`

	// Lines are the node's content lines.
	Lines []string `json:"lines,omitempty"`
}

// Position is a point in flow-space cells.
type Position struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// Edge is an edge in a flow file.
type Edge struct {
	// ID is the edge's identifier. It is required and must be unique.
	ID string `json:"id"`

	// Type is the renderer key. Empty means the built-in default renderer.
	Type string `json:"type,omitempty"`

	// Source and Target name the nodes the edge joins. Both are required.
	Source string `json:"source"`
	Target string `json:"target"`

	// Label is the edge's label.
	Label string `json:"label,omitempty"`

	// SourceHandle and TargetHandle name the handles the edge attaches to.
	SourceHandle string `json:"sourceHandle,omitempty"`
	TargetHandle string `json:"targetHandle,omitempty"`
}

// Parse reads a flow file from r.
func Parse(r io.Reader) (File, error) {
	var f File

	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()

	if err := dec.Decode(&f); err != nil {
		return File{}, fmt.Errorf("parse flow file: %w", err)
	}

	if err := f.Validate(); err != nil {
		return File{}, err
	}

	return f, nil
}

// Load reads a flow file from a path.
func Load(path string) (File, error) {
	fh, err := os.Open(path)
	if err != nil {
		return File{}, fmt.Errorf("open %s: %w", path, err)
	}
	defer fh.Close()

	f, err := Parse(fh)
	if err != nil {
		return File{}, fmt.Errorf("%s: %w", path, err)
	}

	return f, nil
}

// Write writes a flow file to w.
//
// The output is indented and ends with a newline, so it is reviewable in a
// pull request and diffs cleanly.
func Write(w io.Writer, f File) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")

	if err := enc.Encode(f); err != nil {
		return fmt.Errorf("write flow file: %w", err)
	}

	return nil
}

// Save writes a flow file to a path.
func Save(path string, f File) error {
	fh, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create %s: %w", path, err)
	}
	defer fh.Close()

	if err := Write(fh, f); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}

	return nil
}

// Validate reports whether the file describes a usable graph.
func (f File) Validate() error {
	ids := make(map[string]bool, len(f.Nodes))
	for _, n := range f.Nodes {
		if n.ID == "" {
			return fmt.Errorf("flow file: a node has no id")
		}
		if ids[n.ID] {
			return fmt.Errorf("flow file: duplicate node id %q", n.ID)
		}
		ids[n.ID] = true
	}

	edgeIDs := make(map[string]bool, len(f.Edges))
	for _, e := range f.Edges {
		if e.ID == "" {
			return fmt.Errorf("flow file: an edge has no id")
		}
		if edgeIDs[e.ID] {
			return fmt.Errorf("flow file: duplicate edge id %q", e.ID)
		}
		edgeIDs[e.ID] = true

		if !ids[e.Source] {
			return fmt.Errorf("flow file: edge %q has an unknown source %q", e.ID, e.Source)
		}
		if !ids[e.Target] {
			return fmt.Errorf("flow file: edge %q has an unknown target %q", e.ID, e.Target)
		}
	}

	return nil
}

// EngineNodes converts the file's nodes into engine nodes.
func (f File) EngineNodes() []model.Node {
	nodes := make([]model.Node, 0, len(f.Nodes))

	for _, fn := range f.Nodes {
		n := model.NewNode(fn.ID, model.Point{X: fn.Position.X, Y: fn.Position.Y}, fn.Label)
		n.WithType(fn.Type)

		if fn.Width > 0 || fn.Height > 0 {
			n.WithSize(fn.Width, fn.Height)
		}
		if fn.ParentID != "" {
			n.WithParent(fn.ParentID)
		}
		if len(fn.Lines) > 0 {
			n.WithLines(fn.Lines...)
		}

		nodes = append(nodes, n)
	}

	return nodes
}

// EngineEdges converts the file's edges into engine edges.
func (f File) EngineEdges() []model.Edge {
	edges := make([]model.Edge, 0, len(f.Edges))

	for _, fe := range f.Edges {
		e := model.NewEdge(fe.ID, fe.Source, fe.Target)
		e.WithType(fe.Type)
		e.WithLabel(fe.Label)

		if fe.SourceHandle != "" {
			src := fe.SourceHandle
			e.SourceHandleID = &src
		}
		if fe.TargetHandle != "" {
			tgt := fe.TargetHandle
			e.TargetHandleID = &tgt
		}

		edges = append(edges, e)
	}

	return edges
}

// Apply loads the file into a store.
func (f File) Apply(store *engine.Store) error {
	if err := store.SetNodes(f.EngineNodes()); err != nil {
		return fmt.Errorf("set nodes: %w", err)
	}
	if err := store.SetEdges(f.EngineEdges()); err != nil {
		return fmt.Errorf("set edges: %w", err)
	}

	return nil
}

// FromSnapshot builds a flow file from a snapshot.
//
// The result is sorted, so it is stable between runs and diffs cleanly.
func FromSnapshot(snapshot engine.Snapshot) File {
	f := File{
		Nodes: make([]Node, 0, len(snapshot.Nodes())),
		Edges: make([]Edge, 0, len(snapshot.Edges())),
	}

	for _, n := range snapshot.Nodes() {
		f.Nodes = append(f.Nodes, Node{
			ID:       n.ID,
			Type:     n.Type,
			Label:    n.Label,
			Position: Position{X: n.Position.X, Y: n.Position.Y},
			Width:    n.Width,
			Height:   n.Height,
			ParentID: n.ParentID,
			Lines:    n.Lines,
		})
	}

	for _, e := range snapshot.Edges() {
		fn := Edge{
			ID:     e.ID,
			Type:   e.Type,
			Source: e.Source,
			Target: e.Target,
			Label:  e.Label,
		}
		if e.SourceHandleID != nil {
			fn.SourceHandle = *e.SourceHandleID
		}
		if e.TargetHandleID != nil {
			fn.TargetHandle = *e.TargetHandleID
		}
		f.Edges = append(f.Edges, fn)
	}

	return f
}
