package render

import (
	"strings"
	"testing"

	"github.com/ben-coeppicus/bubbleflow/engine"
	"github.com/ben-coeppicus/bubbleflow/model"
	"github.com/charmbracelet/x/exp/golden"
)

// buildStore returns a store with a canvas and two nodes joined by an edge.
func buildStore(t *testing.T, width, height int) *engine.Store {
	t.Helper()

	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	store.SetSize(width, height)

	build := model.NewNode("build", model.Point{X: 2, Y: 2}, "Build")
	build.WithSize(16, 3)

	deploy := model.NewNode("deploy", model.Point{X: 38, Y: 2}, "Deploy")
	deploy.WithSize(16, 3)

	if err := store.SetNodes([]model.Node{build, deploy}); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}
	if err := store.SetEdges([]model.Edge{model.NewEdge("e", "build", "deploy")}); err != nil {
		t.Fatalf("SetEdges: %v", err)
	}

	return store
}

func TestRenderBasic(t *testing.T) {
	store := buildStore(t, 60, 12)

	r := New(Options{})
	frame := r.Render(store.Snapshot(), 60, 12)

	golden.RequireEqual(t, []byte(frame.String()))
}

func TestRenderEdgeTypes(t *testing.T) {
	for _, edgeType := range []string{"straight", "step", "smoothstep"} {
		t.Run(edgeType, func(t *testing.T) {
			store := buildStore(t, 60, 12)
			if err := store.SetEdges([]model.Edge{
				{ID: "e", Source: "build", Target: "deploy", Type: edgeType},
			}); err != nil {
				t.Fatalf("SetEdges: %v", err)
			}

			r := New(Options{})
			frame := r.Render(store.Snapshot(), 60, 12)

			golden.RequireEqual(t, []byte(frame.String()))
		})
	}
}

// TestRenderDefaultEdgeIsOrthogonal checks that an edge with no type is drawn
// as straight runs joined by ninety-degree corners, with no diagonal glyph
// anywhere on the path.
func TestRenderDefaultEdgeIsOrthogonal(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(60, 20)

	// The target is above and to the right of the source, so the path has to
	// turn at least once.
	build := model.NewNode("build", model.Point{X: 2, Y: 10}, "Build")
	build.WithSize(12, 3)

	deploy := model.NewNode("deploy", model.Point{X: 30, Y: 2}, "Deploy")
	deploy.WithSize(12, 3)

	if err := store.SetNodes([]model.Node{build, deploy}); err != nil {
		t.Fatal(err)
	}
	if err := store.SetEdges([]model.Edge{model.NewEdge("e", "build", "deploy")}); err != nil {
		t.Fatal(err)
	}

	r := New(Options{})
	frame := r.Render(store.Snapshot(), 60, 20)

	for _, diagonal := range []rune{'╲', '╱'} {
		if strings.ContainsRune(frame.String(), diagonal) {
			t.Errorf("the default edge drew a %q:\n%s", diagonal, frame.String())
		}
	}

	// A corner glyph is the proof that the path turned.
	corner := false
	for _, r := range frame.String() {
		if r == '┌' || r == '┐' || r == '└' || r == '┘' {
			corner = true
			break
		}
	}
	if !corner {
		t.Errorf("the default edge did not turn:\n%s", frame.String())
	}
}

func TestRenderSelected(t *testing.T) {
	store := buildStore(t, 60, 12)
	store.SetSelection([]string{"build"}, nil)

	r := New(Options{})
	frame := r.Render(store.Snapshot(), 60, 12)

	golden.RequireEqual(t, []byte(frame.String()))
}

func TestRenderBackground(t *testing.T) {
	store := buildStore(t, 40, 10)

	opts := store.Options()
	opts.Chrome.Background.Variant = engine.BackgroundDots
	opts.Chrome.Background.Gap = 3
	store, err := engine.NewStore(opts)
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(40, 10)

	build := model.NewNode("build", model.Point{X: 2, Y: 2}, "Build")
	build.WithSize(16, 3)
	if err := store.SetNodes([]model.Node{build}); err != nil {
		t.Fatal(err)
	}

	r := New(Options{})
	frame := r.Render(store.Snapshot(), 40, 10)

	golden.RequireEqual(t, []byte(frame.String()))
}

func TestRenderASCII(t *testing.T) {
	store := buildStore(t, 60, 12)

	r := New(Options{GlyphSet: engine.GlyphSetASCII})
	frame := r.Render(store.Snapshot(), 60, 12)

	golden.RequireEqual(t, []byte(frame.String()))
}

// TestEdgeMask checks the direction masks that decide which glyph a cell gets.
//
// This is the fiddly part of rasterising an edge, so it is tested directly
// rather than only through the pictures.
func TestEdgeMask(t *testing.T) {
	g := unicodeGlyphs()

	t.Run("a horizontal run", func(t *testing.T) {
		mask := newEdgeMask()
		mask.walkSegment(model.Point{X: 0, Y: 0}, model.Point{X: 4, Y: 0})

		assertGlyph(t, mask, 0, 0, '─')
		assertGlyph(t, mask, 2, 0, '─')
		assertGlyph(t, mask, 4, 0, '─')
	})

	t.Run("a vertical run", func(t *testing.T) {
		mask := newEdgeMask()
		mask.walkSegment(model.Point{X: 0, Y: 0}, model.Point{X: 0, Y: 4})

		assertGlyph(t, mask, 0, 0, '│')
		assertGlyph(t, mask, 0, 2, '│')
		assertGlyph(t, mask, 0, 4, '│')
	})

	t.Run("a corner", func(t *testing.T) {
		mask := newEdgeMask()
		mask.walkSegment(model.Point{X: 0, Y: 0}, model.Point{X: 4, Y: 0})
		mask.walkSegment(model.Point{X: 4, Y: 0}, model.Point{X: 4, Y: 4})

		// The corner arrives from the west and leaves to the south.
		assertGlyph(t, mask, 4, 0, '┐')
	})

	t.Run("the other corner", func(t *testing.T) {
		mask := newEdgeMask()
		mask.walkSegment(model.Point{X: 4, Y: 0}, model.Point{X: 4, Y: 4})
		mask.walkSegment(model.Point{X: 4, Y: 4}, model.Point{X: 0, Y: 4})

		// Arrives from the north, leaves to the west.
		assertGlyph(t, mask, 4, 4, '┘')
	})

	t.Run("a diagonal", func(t *testing.T) {
		mask := newEdgeMask()
		mask.walkSegment(model.Point{X: 0, Y: 0}, model.Point{X: 4, Y: 4})

		assertGlyph(t, mask, 0, 0, '╲')
		assertGlyph(t, mask, 2, 2, '╲')
		assertGlyph(t, mask, 4, 4, '╲')
	})

	t.Run("an empty cell has no glyph", func(t *testing.T) {
		mask := newEdgeMask()
		mask.walkSegment(model.Point{X: 0, Y: 0}, model.Point{X: 4, Y: 0})

		if _, ok := mask.glyphFor(0, 5, g); ok {
			t.Error("a cell the line does not touch should have no glyph")
		}
	})
}

func assertGlyph(t *testing.T, mask *edgeMask, x, y int, want rune) {
	t.Helper()

	got, ok := mask.glyphFor(x, y, unicodeGlyphs())
	if !ok {
		t.Errorf("cell (%d,%d) has no glyph, want %q", x, y, want)
		return
	}
	if got != want {
		t.Errorf("cell (%d,%d) = %q, want %q", x, y, got, want)
	}
}

// TestRenderIsPure checks that rendering the same snapshot twice gives the
// same output.
func TestRenderIsPure(t *testing.T) {
	store := buildStore(t, 60, 12)
	r := New(Options{})

	first := r.Render(store.Snapshot(), 60, 12).String()
	second := r.Render(store.Snapshot(), 60, 12).String()

	if first != second {
		t.Error("two renders of the same snapshot should be identical")
	}
}

// TestRenderCulls checks that a node outside the canvas is not drawn.
func TestRenderCulls(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(20, 10)

	inside := model.NewNode("inside", model.Point{X: 1, Y: 1}, "In")
	inside.WithSize(10, 3)
	outside := model.NewNode("outside", model.Point{X: 500, Y: 500}, "Out")
	outside.WithSize(10, 3)

	if err := store.SetNodes([]model.Node{inside, outside}); err != nil {
		t.Fatal(err)
	}

	r := New(Options{})
	frame := r.Render(store.Snapshot(), 20, 10)

	if strings.Contains(frame.String(), "Out") {
		t.Error("a node outside the canvas should not be drawn")
	}
	if !strings.Contains(frame.String(), "In") {
		t.Error("a node inside the canvas should be drawn")
	}
}
