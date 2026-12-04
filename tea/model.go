// Package tea adapts bubbleflow to Bubble Tea.
//
// The adapter is thin on purpose. The engine lives in [engine] and knows
// nothing about terminals; the renderer lives in [render] and knows nothing
// about Bubble Tea. This package translates between them:
//
//   - Bubble Tea's key and mouse messages become [model.KeyEvent] and
//     [model.PointerEvent];
//   - the store's snapshot becomes a frame, and the frame becomes a view.
//
// A host that wants to embed the flow in a larger program uses [Model.Handle]
// rather than [Model.Update], so that it can decide what the flow consumes and
// what it keeps for itself.
package tea

import (
	"errors"
	"os"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/ben-coeppicus/bubbleflow/engine"
	"github.com/ben-coeppicus/bubbleflow/model"
	stdpanels "github.com/ben-coeppicus/bubbleflow/panels"
	"github.com/ben-coeppicus/bubbleflow/render"
)

// The smallest terminal the flow is usable in.
//
// Below this the adapter shows a resize hint rather than a broken canvas
// (REQ-QUAL-040).
const (
	MinWidth  = 40
	MinHeight = 10
)

// Options configures the adapter.
type Options struct {
	// Store is the graph the flow shows. It is required.
	Store *engine.Store

	// Renderer draws the graph. When it is nil a renderer with the dark
	// theme is used.
	Renderer *render.Renderer

	// Title is set as the terminal's window title.
	Title string

	// DisableAltScreen keeps the flow in the normal screen buffer, so that
	// the terminal scrolls instead of being replaced.
	DisableAltScreen bool

	// Panels are the blocks of content drawn on top of the graph. When it
	// is nil the standard panels are used, as enabled by the store's
	// options; a host that wants its own supplies them here.
	//
	// A host panel at the same position as a standard one replaces it
	// (REQ-CHROME-023).
	Panels []render.PanelContent

	// OnChromeClick is called when a pointer event lands on a piece of
	// chrome: a panel, a toolbar or a control.
	//
	// It reports whether it handled the event. When it did not, the flow
	// handles it itself — a control button performs its action.
	OnChromeClick func(id string, ev model.PointerEvent) bool

	// OnToolbarClick is called when a pointer event lands on a toolbar.
	//
	// It is a convenience for the common case: the host is told which
	// toolbar was clicked, so that it can work out which button was
	// (REQ-CHROME-033).
	OnToolbarClick func(id string, ev model.PointerEvent) bool
}

// Model is the Bubble Tea model of a flow.
//
// It implements [tea.Model], so it can be given straight to
// [tea.NewProgram]. It also exposes [Model.Handle] for hosts that embed the
// flow in a larger program.
type Model struct {
	store    *engine.Store
	renderer *render.Renderer
	opts     Options

	width  int
	height int

	// started records that the flow has been laid out at least once, so
	// that the initialisation event fires once, after the first render.
	started bool

	// enabled says whether the flow consumes input. A host that runs a
	// modal interaction suspends the flow while it does (REQ-KEYS-012).
	enabled bool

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

	// panning records that a gesture is in progress, so that the adapter
	// ticks the engine's auto-pan while it is.
	panning bool

	// animatingViewport records that a viewport animation tick is pending,
	// so that the adapter does not schedule one tick per message.
	animatingViewport bool

	// The last frame drawn, and the state it was drawn from. The frame is
	// what a pointer event is resolved against, to find the chrome.
	lastFrame *render.Frame
	lastRev   uint64
	lastW     int
	lastH     int
}

// New returns a model for the given options.
//
// It returns an error when no store is given: a flow without a graph cannot
// be rendered, and there is nothing sensible to fall back to
// (REQ-QUAL-001).
func New(opts Options) (*Model, error) {
	if opts.Store == nil {
		return nil, ErrNoStore
	}
	if opts.Renderer == nil {
		opts.Renderer = render.New(render.Options{Theme: render.DefaultDarkTheme()})
	}

	opts.Panels = mergePanels(opts.Store, opts.Renderer, opts.Panels)
	opts.Renderer.SetPanels(opts.Panels)

	return &Model{
		store:    opts.Store,
		renderer: opts.Renderer,
		opts:     opts,
		enabled:  true,
	}, nil
}

// MustNew returns a model for the given options, and panics if there is
// none.
//
// It is the convenience for a program whose store is known to be there.
func MustNew(opts Options) *Model {
	model, err := New(opts)
	if err != nil {
		panic("bubbleflow/tea: " + err.Error())
	}
	return model
}

// ErrNoStore is returned by [New] when no store was given.
var ErrNoStore = errors.New("bubbleflow/tea: Options.Store is required")

// mergePanels combines the standard panels with the host's.
//
// A host panel at the same position as a standard one replaces it, and a host
// panel elsewhere is added (REQ-CHROME-023).
func mergePanels(store *engine.Store, renderer *render.Renderer, host []render.PanelContent) []render.PanelContent {
	opts := store.Options()

	var standard []render.PanelContent
	if opts.Chrome.Panels.EnableHelp {
		standard = append(standard, stdpanels.NewHelpBar(stdpanels.HelpOptions{
			KeyMap: opts.Interaction.KeyMap,
		}))
	}
	if opts.Chrome.Panels.EnableInspector {
		standard = append(standard, stdpanels.NewInspector(stdpanels.InspectorOptions{}))
	}
	if opts.Chrome.Panels.EnablePalette {
		standard = append(standard, stdpanels.NewPalette(stdpanels.PaletteOptions{
			Registry: renderer,
		}))
	}

	if len(host) == 0 {
		return standard
	}

	merged := make([]render.PanelContent, 0, len(standard)+len(host))
	merged = append(merged, standard...)

	for _, panel := range host {
		if panel == nil {
			continue
		}
		replaced := false
		for i, existing := range merged {
			if existing.ID() == panel.ID() || existing.Position() == panel.Position() {
				merged[i] = panel
				replaced = true
				break
			}
		}
		if !replaced {
			merged = append(merged, panel)
		}
	}

	return merged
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
func (m *Model) Store() *engine.Store { return m.store }

// SetEnabled says whether the flow consumes input.
//
// While it is disabled the flow ignores every key and every pointer event,
// which is what a host needs when it runs a modal interaction of its own
// (REQ-KEYS-012).
func (m *Model) SetEnabled(enabled bool) { m.enabled = enabled }

// Suspend stops the flow from consuming input.
func (m *Model) Suspend() { m.SetEnabled(false) }

// Resume lets the flow consume input again.
func (m *Model) Resume() { m.SetEnabled(true) }

// Enabled reports whether the flow consumes input.
func (m *Model) Enabled() bool { return m.enabled }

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

	// A viewport animation needs a tick to advance it (REQ-VIEW-060).
	if !m.animatingViewport && m.hasViewportAnimation() {
		m.animatingViewport = true
		return handled, tea.Batch(cmd, m.viewportAnimationTick())
	}

	// A gesture near the edge of the canvas needs the engine's auto-pan to
	// be advanced (REQ-INPUT-140).
	if m.panning && !m.hasPendingTick() {
		return handled, tea.Batch(cmd, m.autoPanTick())
	}

	return handled, cmd
}

// handle processes a message.
func (m *Model) handle(msg tea.Msg) (bool, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.store.SetSize(msg.Width, msg.Height)
		return true, nil

	case tea.KeyPressMsg:
		if !m.enabled {
			return false, nil
		}
		handled := m.store.HandleKey(keyEvent(msg))
		if m.store.QuitRequested() {
			// The user asked the program to end. The engine only records
			// the request; ending the program is the adapter's job
			// (REQ-KEYS-014).
			return true, tea.Quit
		}
		return handled, nil

	case tea.KeyReleaseMsg:
		if !m.enabled {
			return false, nil
		}
		m.store.HandleKey(model.KeyEvent{Key: msg.String(), Released: true})
		return false, nil

	case tea.MouseClickMsg:
		if !m.enabled {
			return false, nil
		}
		return m.handleClick(msg)

	case tea.MouseReleaseMsg:
		if !m.enabled {
			return false, nil
		}
		m.store.HandlePointer(pointerEvent(model.PointerUp, tea.Mouse(msg)))
		return true, nil

	case tea.MouseMotionMsg:
		if !m.enabled {
			return false, nil
		}
		m.store.HandlePointer(pointerEvent(model.PointerMove, tea.Mouse(msg)))
		return true, nil

	case tea.MouseWheelMsg:
		if !m.enabled {
			return false, nil
		}
		// The chrome is resolved before the event reaches the engine: a
		// wheel over a panel must not zoom the graph behind it
		// (REQ-VIEW-040, REQ-INPUT-120).
		if id, ok := m.chromeHit(tea.Mouse(msg)); ok {
			if m.handleChrome(id, wheelEvent(tea.Mouse(msg))) {
				return true, nil
			}
		}
		m.store.HandlePointer(wheelEvent(tea.Mouse(msg)))
		return true, nil

	case frameMsg:
		m.frame++
		if m.hasAnimatedEdges() {
			return true, m.animationTick()
		}
		m.animating = false
		return true, nil

	case autoPanMsg:
		if m.store.Tick(autoPanInterval) {
			return true, m.autoPanTick()
		}
		return true, nil

	case viewportAnimationMsg:
		if m.store.AdvanceAnimation(viewportAnimationInterval) {
			return true, m.viewportAnimationTick()
		}
		m.animatingViewport = false
		return true, nil
	}

	return false, nil
}

// frameMsg asks for the next frame of an animation.
type frameMsg struct{}

// autoPanMsg asks the engine to advance its auto-pan.
type autoPanMsg struct{}

// viewportAnimationMsg asks the engine to advance its viewport animation.
type viewportAnimationMsg struct{}

// animationTick schedules the next frame of an animation.
func (m *Model) animationTick() tea.Cmd {
	return tea.Tick(animationInterval, func(time.Time) tea.Msg {
		return frameMsg{}
	})
}

// animationInterval is how often an animated edge is redrawn.
const animationInterval = 100 * time.Millisecond

// viewportAnimationInterval is how often a viewport animation is advanced.
//
// It is short enough that the animation looks smooth, and long enough that
// the terminal is not flooded with redraws.
const viewportAnimationInterval = 16 * time.Millisecond

// viewportAnimationTick schedules the next viewport animation step.
func (m *Model) viewportAnimationTick() tea.Cmd {
	return tea.Tick(viewportAnimationInterval, func(time.Time) tea.Msg {
		return viewportAnimationMsg{}
	})
}

// hasViewportAnimation reports whether the engine is animating the viewport.
func (m *Model) hasViewportAnimation() bool {
	_, ok := m.store.Animation()
	return ok
}

// autoPanInterval is how often the auto-pan advances.
const autoPanInterval = 50 * time.Millisecond

// autoPanTick schedules the next auto-pan step.
func (m *Model) autoPanTick() tea.Cmd {
	return tea.Tick(autoPanInterval, func(time.Time) tea.Msg {
		return autoPanMsg{}
	})
}

// hasPendingTick reports whether the engine has a gesture in progress.
func (m *Model) hasPendingTick() bool {
	return m.store.Gesture().Active()
}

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
	if m.width < MinWidth || m.height < MinHeight {
		return m.resizeView()
	}

	frame := m.frame_()

	view := tea.NewView(frame.String())
	view.AltScreen = m.useAltScreen()
	view.WindowTitle = m.opts.Title

	// The mouse is only reported when the flow wants it, which the host
	// decides through the store's options.
	if m.store.Options().Interaction.EnableMouse {
		view.MouseMode = tea.MouseModeCellMotion
	}

	// The initialisation event fires once the canvas has been drawn, which
	// is the moment a fit or a pan is meaningful (REQ-EVENT-010).
	if !m.started {
		m.started = true
		m.store.NotifyInit()
	}

	return view
}

// resizeView returns the view shown when the terminal is too small.
func (m *Model) resizeView() tea.View {
	message := "Terminal too small — resize to at least 40×10"
	view := tea.NewView(message)
	view.AltScreen = m.useAltScreen()
	view.WindowTitle = m.opts.Title
	return view
}

// frame_ returns the frame to draw, reusing the last one when nothing has
// changed.
//
// The renderer is a pure function of the snapshot, so a frame that was drawn
// from an unchanged store is still correct (REQ-RENDER-083).
func (m *Model) frame_() *render.Frame {
	rev := m.store.Revision()

	// An animated edge changes every frame, so the frame is never reused.
	if !m.hasAnimatedEdges() && m.lastFrame != nil &&
		m.lastRev == rev && m.lastW == m.width && m.lastH == m.height {
		return m.lastFrame
	}

	frame := m.renderer.RenderFrame(m.store.Snapshot(), m.width, m.height, m.frame)

	m.lastFrame = frame
	m.lastRev = rev
	m.lastW = m.width
	m.lastH = m.height

	return frame
}
