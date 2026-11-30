// Package tea adapts bubbleflow to Bubble Tea.
//
// The adapter is thin on purpose. The engine lives in [core] and knows nothing
// about terminals; the renderer lives in [render] and knows nothing about
// Bubble Tea. This package translates between them:
//
//   - Bubble Tea's key and mouse messages become [core.KeyEvent] and
//     [core.PointerEvent];
//   - the store's snapshot becomes a frame, and the frame becomes a view.
//
// A host that wants to embed the flow in a larger program uses [Model.Handle]
// rather than [Model.Update], so that it can decide what the flow consumes and
// what it keeps for itself.
package tea

import (
	"os"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/ben-coeppicus/bubbleflow/core"
	stdpanels "github.com/ben-coeppicus/bubbleflow/panels"
	"github.com/ben-coeppicus/bubbleflow/render"
)

// Options configures the adapter.
type Options struct {
	// Store is the graph the flow shows. It is required.
	Store *core.Store

	// Renderer draws the graph. When it is nil a renderer with the dark
	// theme is used.
	Renderer *render.Renderer

	// Title is set as the terminal's window title.
	Title string

	// DisableAltScreen keeps the flow in the normal screen buffer, so the
	// terminal scrolls instead of being replaced.
	DisableAltScreen bool

	// Panels are the blocks of content drawn on top of the graph. When it is
	// nil the standard panels are used, as enabled by the store's options;
	// a host that wants its own supplies them here.
	Panels []render.PanelContent
}

// Model is the Bubble Tea model of a flow.
//
// It implements [tea.Model], so it can be given straight to
// [tea.NewProgram]. It also exposes [Model.Handle] for hosts that embed the
// flow in a larger program.
type Model struct {
	store    *core.Store
	renderer *render.Renderer
	opts     Options

	width  int
	height int

	// started records that the flow has been laid out at least once, so
	// that the initialisation event fires once, after the first render.
	started bool

	// The last click, so that two clicks close together can be recognised
	// as a double click.
	lastClick  time.Time
	lastClickX int
	lastClickY int

	// frame counts the frames drawn. It is what shifts the dash pattern of
	// an animated edge, which is what makes the animation move.
	frame int

	// animating records that an animation tick is pending, so that the
	// adapter does not schedule one tick per message.
	animating bool
}

// New returns a model for the given options.
//
// It panics if no store is given, because a flow without a graph cannot be
// rendered and there is nothing sensible to fall back to.
func New(opts Options) *Model {
	if opts.Store == nil {
		panic("bubbleflow/tea: Options.Store is required")
	}
	if opts.Renderer == nil {
		opts.Renderer = render.New(render.Options{Theme: render.DefaultDarkTheme()})
	}

	if opts.Panels == nil {
		opts.Panels = standardPanels(opts.Store)
	}
	opts.Renderer.SetPanels(opts.Panels)

	return &Model{
		store:    opts.Store,
		renderer: opts.Renderer,
		opts:     opts,
	}
}

// standardPanels returns the panels the store's options ask for.
//
// The library ships these three — the help bar, the inspector and the palette
// — and a host that wants different ones passes them in [Options.Panels].
func standardPanels(store *core.Store) []render.PanelContent {
	opts := store.Options()

	var panels []render.PanelContent

	if opts.Chrome.Panels.EnableHelp {
		panels = append(panels, stdpanels.NewHelpBar(stdpanels.HelpOptions{
			KeyMap: opts.Interaction.KeyMap,
		}))
	}
	if opts.Chrome.Panels.EnableInspector {
		panels = append(panels, stdpanels.NewInspector(stdpanels.InspectorOptions{}))
	}
	if opts.Chrome.Panels.EnablePalette {
		panels = append(panels, stdpanels.NewPalette(stdpanels.PaletteOptions{}))
	}

	return panels
}

// useAltScreen reports whether the flow should draw in the alternate screen.
//
// A recording wants the normal screen: the alternate screen is restored when
// the program exits, so a transcript taken afterwards would be empty. The
// environment variable lets a recording ask for the normal screen without
// every example having to know about it.
func (m *Model) useAltScreen() bool {
	if m.opts.DisableAltScreen {
		return false
	}
	return os.Getenv(NoAltScreenEnv) == ""
}

// NoAltScreenEnv is the environment variable that keeps a flow in the normal
// screen buffer. A VHS tape sets it, so that the transcript it records still
// holds the graph after the program has exited.
const NoAltScreenEnv = "BUBBLEFLOW_NO_ALT_SCREEN"

// Store returns the store the flow shows.
func (m *Model) Store() *core.Store { return m.store }

// Init implements [tea.Model].
func (m *Model) Init() tea.Cmd { return nil }

// Update implements [tea.Model].
//
// It forwards the messages the flow cares about and ignores the rest, so that a
// host may use the same program for the flow and for its own chrome.
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	_, cmd := m.Handle(msg)
	return m, cmd
}

// Handle processes a message and reports whether the flow consumed it.
//
// A host that embeds the flow calls this instead of [Model.Update], and keeps
// the messages the flow did not consume.
func (m *Model) Handle(msg tea.Msg) (bool, tea.Cmd) {
	handled, cmd := m.handle(msg)

	// An animated edge needs a tick to move its dash pattern. The tick is
	// scheduled here rather than in Update, so that a host that drives the
	// flow through Handle animates too.
	if !m.animating && m.hasAnimatedEdges() {
		m.animating = true
		return handled, tea.Batch(cmd, m.animationTick())
	}

	return handled, cmd
}

// handle processes a message.
func (m *Model) handle(msg tea.Msg) (bool, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.store.SetSize(msg.Width, msg.Height)

		// The initialisation event fires once the canvas has a size, which
		// is the moment a fit or a pan is meaningful. Firing it here
		// rather than from View means a host that fits the view in its
		// handler is fitted *before* the frame is drawn.
		if !m.started {
			m.started = true
			m.store.NotifyInit()
		}
		return true, nil

	case tea.KeyPressMsg:
		if m.store.HandleKey(keyEvent(msg)) {
			return true, nil
		}
		return false, nil

	case tea.MouseClickMsg:
		return m.handleClick(msg)

	case tea.MouseReleaseMsg:
		m.store.HandlePointer(pointerEvent(core.PointerUp, tea.Mouse(msg)))
		return true, nil

	case tea.MouseMotionMsg:
		m.store.HandlePointer(pointerEvent(core.PointerMove, tea.Mouse(msg)))
		return true, nil

	case tea.MouseWheelMsg:
		m.store.HandlePointer(wheelEvent(tea.Mouse(msg)))
		return true, nil

	case frameMsg:
		m.frame++
		if m.hasAnimatedEdges() {
			return true, m.animationTick()
		}
		m.animating = false
		return true, nil
	}

	return false, nil
}

// frameMsg asks for the next frame of an animation.
type frameMsg struct{}

// animationTick schedules the next frame of an animation.
func (m *Model) animationTick() tea.Cmd {
	return tea.Tick(animationInterval, func(time.Time) tea.Msg {
		return frameMsg{}
	})
}

// animationInterval is how often an animated edge is redrawn.
const animationInterval = 100 * time.Millisecond

// hasAnimatedEdges reports whether the graph has an animated edge.
func (m *Model) hasAnimatedEdges() bool {
	for _, edge := range m.store.Snapshot().Edges() {
		if edge.Animated {
			return true
		}
	}
	return false
}

// View implements [tea.Model].
func (m *Model) View() tea.View {
	frame := m.renderer.RenderFrame(m.store.Snapshot(), m.width, m.height, m.frame)

	view := tea.NewView(frame.String())
	view.AltScreen = m.useAltScreen()
	view.WindowTitle = m.opts.Title

	// The mouse is only reported when the flow wants it, which the host
	// decides through the store's options.
	if m.store.Options().Interaction.EnableMouse {
		view.MouseMode = tea.MouseModeCellMotion
	}

	return view
}
