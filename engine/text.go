package engine

import (
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/ben-coeppicus/bubbleflow/model"
)

// WriteText writes the graph as an indented plain-text tree.
//
// This is the terminal's answer to the DOM's accessibility tree: it is
// readable by a screen reader, diffable between runs, and useful in a log.
//
// The output is deterministic — the nodes are sorted by id and the edges by
// their endpoints — so two exports of the same graph are byte-identical.
//
//	▸ build [service]
//	  ▸ deploy [service]
//	    edges: build → deploy
func WriteText(w io.Writer, snapshot Snapshot) error {
	nodes := snapshot.Nodes()

	byID := make(map[string]model.Node, len(nodes))
	children := make(map[string][]string)
	roots := make([]string, 0, len(nodes))

	for _, node := range nodes {
		byID[node.ID] = node
	}

	for _, node := range nodes {
		if node.ParentID == "" {
			roots = append(roots, node.ID)
			continue
		}
		if _, ok := byID[node.ParentID]; !ok {
			// A parent that does not exist leaves the node a root
			// (REQ-SUB-002).
			roots = append(roots, node.ID)
			continue
		}
		children[node.ParentID] = append(children[node.ParentID], node.ID)
	}

	sort.Strings(roots)
	for id := range children {
		sort.Strings(children[id])
	}

	edges := snapshot.Edges()
	sort.Slice(edges, func(i, j int) bool {
		if edges[i].Source != edges[j].Source {
			return edges[i].Source < edges[j].Source
		}
		if edges[i].Target != edges[j].Target {
			return edges[i].Target < edges[j].Target
		}
		return edges[i].ID < edges[j].ID
	})

	edgesBySource := make(map[string][]model.Edge)
	for _, edge := range edges {
		edgesBySource[edge.Source] = append(edgesBySource[edge.Source], edge)
	}

	var write func(id string, depth int) error
	write = func(id string, depth int) error {
		node, ok := byID[id]
		if !ok {
			return nil
		}

		indent := strings.Repeat("  ", depth)

		name := node.Label
		if name == "" {
			name = node.ID
		}
		line := fmt.Sprintf("%s▸ %s", indent, name)
		if node.Type != "" {
			line += fmt.Sprintf(" [%s]", node.Type)
		}
		if _, err := fmt.Fprintln(w, line); err != nil {
			return err
		}

		for _, child := range children[id] {
			if err := write(child, depth+1); err != nil {
				return err
			}
		}

		for _, edge := range edgesBySource[id] {
			target := edge.Target
			if node, ok := byID[target]; ok && node.Label != "" {
				target = node.Label
			}
			if _, err := fmt.Fprintf(w, "%s  edges: %s → %s\n", indent, name, target); err != nil {
				return err
			}
		}

		return nil
	}

	for _, id := range roots {
		if err := write(id, 0); err != nil {
			return err
		}
	}

	return nil
}
