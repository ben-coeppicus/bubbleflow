package tea_test

import (
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/ben-coeppicus/bubbleflow/internal/testutil"
)

// snapshot_test.go — the recorded frames of every scene.

// buildShowcase compiles the showcase program, which is the program the
// recordings are made from.
func buildShowcase(t *testing.T) string {
	t.Helper()

	binary := filepath.Join(t.TempDir(), "showcase")

	cmd := exec.Command("go", "build", "-o", binary, "../examples/showcase")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build showcase: %v\n%s", err, out)
	}

	return binary
}

// runScene starts the showcase in a scene and waits for it to settle.
func runScene(t *testing.T, scene, label string) *testutil.Screen {
	t.Helper()

	screen := testutil.NewDefaultScreen(t)

	cmd := exec.Command(buildShowcase(t), "-scene", scene)
	screen.Run(cmd)

	screen.WaitFor(label, 60*time.Second)

	return screen
}

// snapshotScene runs a scene and asserts the screen against the committed
// cell-level snapshot.
func snapshotScene(t *testing.T, scene, label string) {
	t.Helper()

	screen := runScene(t, scene, label)
	screen.RequireSnapshot()
}

// TestSnapshotBasic covers the "basic" tape.
func TestSnapshotBasic(t *testing.T) {
	screen := runScene(t, "basic", "Hello")
	screen.RequireSnapshot()

	// A cell-level assertion says exactly what is where (REQ-REC-030).
	screen.RequireContains("Hello")
	screen.RequireContains("World")
	screen.RequireContains("─")
}

// TestSnapshotDragNode covers the "drag-node" tape.
func TestSnapshotDragNode(t *testing.T) {
	snapshotScene(t, "drag", "Drag me")
}

// TestSnapshotConnect covers the "connect" tape.
func TestSnapshotConnect(t *testing.T) {
	snapshotScene(t, "connect", "Connect from")
}

// TestSnapshotReconnect covers the "reconnect" tape.
func TestSnapshotReconnect(t *testing.T) {
	snapshotScene(t, "reconnect", "Reconnect me")
}

// TestSnapshotSelect covers the "select" tape.
func TestSnapshotSelect(t *testing.T) {
	snapshotScene(t, "select", "Select me")
}

// TestSnapshotMultiSelect covers the "multi-select" tape.
func TestSnapshotMultiSelect(t *testing.T) {
	snapshotScene(t, "multi-select", "First")
}

// TestSnapshotDelete covers the "delete" tape.
func TestSnapshotDelete(t *testing.T) {
	snapshotScene(t, "delete", "Delete me")
}

// TestSnapshotPanZoom covers the "pan-zoom" tape.
func TestSnapshotPanZoom(t *testing.T) {
	snapshotScene(t, "pan-zoom", "Pan me")
}

// TestSnapshotFitView covers the "fit-view" tape.
func TestSnapshotFitView(t *testing.T) {
	snapshotScene(t, "fit-view", "Fit me")
}

// TestSnapshotKeyboard covers the "keyboard" tape.
func TestSnapshotKeyboard(t *testing.T) {
	snapshotScene(t, "keyboard", "Focus me")
}

// TestSnapshotResize covers the "resize" tape.
func TestSnapshotResize(t *testing.T) {
	snapshotScene(t, "resize", "Resize me")
}

// TestSnapshotSubflow covers the "subflow" tape.
func TestSnapshotSubflow(t *testing.T) {
	snapshotScene(t, "subflow", "Group")
}

// TestSnapshotChrome covers the "chrome" tape.
func TestSnapshotChrome(t *testing.T) {
	screen := runScene(t, "chrome", "Chrome")
	screen.RequireSnapshot()

	// The controls are drawn: the zoom buttons and the lock (REQ-CHROME-010).
	screen.RequireContains("⊕")
	screen.RequireContains("⊖")
}

// TestSnapshotPanels covers the "panels" tape.
func TestSnapshotPanels(t *testing.T) {
	snapshotScene(t, "panels", "Panels")
}

// TestSnapshotEdgeTypes covers the "edge-types" tape.
func TestSnapshotEdgeTypes(t *testing.T) {
	snapshotScene(t, "edge-types", "Bezier")
}

// TestSnapshotMarkers covers the "markers" tape.
func TestSnapshotMarkers(t *testing.T) {
	snapshotScene(t, "markers", "Arrow")
}

// TestSnapshotAnimated covers the "animated" tape.
//
// The animation depends on the clock, so its tape cannot be reproduced. The
// snapshot is of the first frame, which is stable (REQ-REC-021a).
func TestSnapshotAnimated(t *testing.T) {
	snapshotScene(t, "animated", "Animated")
}

// TestSnapshotToolbars covers the "toolbars" tape.
func TestSnapshotToolbars(t *testing.T) {
	snapshotScene(t, "toolbars", "Toolbar")
}

// TestSnapshotZoomedOut covers the "zoomed-out" tape.
func TestSnapshotZoomedOut(t *testing.T) {
	snapshotScene(t, "zoomed-out", "Overview")
}

// TestSnapshotExportText covers the "export-text" tape.
//
// The scene is not a screen: the program prints the text tree and waits, so
// the snapshot is of what it printed.
//
// The wait is on the last line the program prints, not on the scene's label,
// which is empty for this scene: an empty label is contained in everything,
// so the wait would return before the program had printed anything, and the
// snapshot would depend on how fast the machine is.
func TestSnapshotExportText(t *testing.T) {
	screen := runScene(t, "export-text", "press any key to exit")
	screen.RequireSnapshot()
}
