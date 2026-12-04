package render

import (
	"math"

	"charm.land/lipgloss/v2"
)

// dirMask records the directions in which a line passes through a cell.
//
// A cell that a horizontal line runs through connects east and west, and so has
// the mask E|W. A cell where the line turns connects only the two directions it
// actually uses, which is what makes the corner glyphs come out right.
type dirMask uint8

const (
	dirN dirMask = 1 << iota
	dirE
	dirS
	dirW
	dirNE
	dirNW
	dirSE
	dirSW
)

// glyphs is a set of glyphs used to draw the graph.
type glyphs struct {
	// junction maps a direction mask to the glyph that represents it.
	junction map[dirMask]rune

	// fallback is used for a mask the junction table does not cover.
	fallback rune

	handleSource  rune
	handleTarget  rune
	handleHover   rune
	handleInvalid rune

	// markerArrow and markerArrowClosed are indexed by direction: east,
	// west, south, north. An arrow points the way the edge goes.
	markerArrow       [4]rune
	markerArrowClosed [4]rune

	markerCircle    rune
	markerSquare    rune
	markerDiamond   rune
	backgroundDot   rune
	backgroundLineH rune
	backgroundLineV rune
	backgroundCross rune

	// controlZoomIn, controlZoomOut, controlFit and controlLock are the
	// buttons of the control stack.
	//
	// Every one of them is one cell wide. A glyph that is wider — an emoji,
	// say — makes its button wider than the others and pushes it out of the
	// space the renderer gave it (REQ-CHROME-016).
	controlZoomIn  rune
	controlZoomOut rune
	controlFit     rune
	controlLock    rune
	controlUnlock  rune

	// selectionH and selectionV draw the rubber band, which is dashed.
	selectionH rune
	selectionV rune

	// resizeCorner marks a resize corner of the focused node.
	resizeCorner rune

	// ascii says whether the set is the ASCII one, which cannot draw
	// box-drawing characters.
	ascii bool

	// border is the frame drawn around a node.
	border lipgloss.Border
}

// The directions an arrow can point.
const (
	arrowEast = iota
	arrowWest
	arrowSouth
	arrowNorth
)

// arrowDirection returns the index of the direction a step points in.
//
// The dominant axis wins, so that a step that is mostly horizontal points
// east or west even when it drifts a little vertically.
func arrowDirection(dx, dy float64) int {
	switch {
	case dx == 0 && dy == 0:
		return arrowEast
	case math.Abs(dx) >= math.Abs(dy):
		if dx > 0 {
			return arrowEast
		}
		return arrowWest
	case dy > 0:
		return arrowSouth
	default:
		return arrowNorth
	}
}

// asciiBorder is the frame used by the ASCII glyph set.
//
// It is a value rather than a type, because a lipgloss border is a struct of
// strings.
var asciiBorder = lipgloss.Border{
	TopLeft:     "+",
	Top:         "-",
	TopRight:    "+",
	Left:        "|",
	Right:       "|",
	BottomLeft:  "+",
	Bottom:      "-",
	BottomRight: "+",
}

// unicodeGlyphs is the default set: Unicode box-drawing characters.
//
// The vocabulary is the one the requirements name: rounded corners `╭╮╰╯`
// for the default, input and output nodes, the edge glyphs `─│┌┐└┘├┤┬┴┼`,
// and the handle glyphs `●` `○` `◉` `×` (REQ-RENDER-045, REQ-RENDER-050).
func unicodeGlyphs() glyphs {
	return glyphs{
		junction: map[dirMask]rune{
			dirE | dirW:               '─',
			dirN | dirS:               '│',
			dirE | dirS:               '┌',
			dirS | dirW:               '┐',
			dirN | dirE:               '└',
			dirN | dirW:               '┘',
			dirN | dirS | dirE:        '├',
			dirN | dirS | dirW:        '┤',
			dirE | dirW | dirS:        '┬',
			dirE | dirW | dirN:        '┴',
			dirN | dirE | dirS | dirW: '┼',
			dirSE | dirNW:             '╲',
			dirNE | dirSW:             '╱',
			dirE:                      '─',
			dirW:                      '─',
			dirN:                      '│',
			dirS:                      '│',
			dirSE:                     '╲',
			dirNW:                     '╲',
			dirNE:                     '╱',
			dirSW:                     '╱',
		},
		fallback:          ' ',
		handleSource:      '●',
		handleTarget:      '○',
		handleHover:       '◉',
		handleInvalid:     '×',
		markerArrow:       [4]rune{'>', '<', 'v', '^'},
		markerArrowClosed: [4]rune{'▶', '◀', '▼', '▲'},
		markerCircle:      '○',
		markerSquare:      '□',
		markerDiamond:     '◆',
		backgroundDot:     '·',
		backgroundLineH:   '─',
		backgroundLineV:   '│',
		backgroundCross:   '┼',
		controlZoomIn:     '⊕',
		controlZoomOut:    '⊖',
		controlFit:        '⤢',
		controlLock:       '▣',
		controlUnlock:     '▢',
		selectionH:        '╌',
		selectionV:        '╎',
		resizeCorner:      '▪',
		border:            lipgloss.RoundedBorder(),
	}
}

// asciiGlyphs is the fallback set for terminals that mangle Unicode.
func asciiGlyphs() glyphs {
	return glyphs{
		junction: map[dirMask]rune{
			dirE | dirW:               '-',
			dirN | dirS:               '|',
			dirE | dirS:               '+',
			dirS | dirW:               '+',
			dirN | dirE:               '+',
			dirN | dirW:               '+',
			dirN | dirS | dirE:        '+',
			dirN | dirS | dirW:        '+',
			dirE | dirW | dirS:        '+',
			dirE | dirW | dirN:        '+',
			dirN | dirE | dirS | dirW: '+',
			dirSE | dirNW:             '\\',
			dirNE | dirSW:             '/',
			dirE:                      '-',
			dirW:                      '-',
			dirN:                      '|',
			dirS:                      '|',
			dirSE:                     '\\',
			dirNW:                     '\\',
			dirNE:                     '/',
			dirSW:                     '/',
		},
		fallback:          ' ',
		handleSource:      '*',
		handleTarget:      'o',
		handleHover:       '+',
		handleInvalid:     'x',
		markerArrow:       [4]rune{'>', '<', 'v', '^'},
		markerArrowClosed: [4]rune{'>', '<', 'v', '^'},
		markerCircle:      'o',
		markerSquare:      '#',
		markerDiamond:     '*',
		backgroundDot:     '.',
		backgroundLineH:   '-',
		backgroundLineV:   '|',
		backgroundCross:   '+',
		controlZoomIn:     '+',
		controlZoomOut:    '-',
		controlFit:        'F',
		controlLock:       'L',
		controlUnlock:     'U',
		selectionH:        '-',
		selectionV:        '|',
		resizeCorner:      '#',
		ascii:             true,
		border:            asciiBorder,
	}
}

// nerdFontGlyphs uses Nerd Font icons for the handles and the markers.
//
// The junctions are the ordinary box-drawing characters, which a Nerd Font
// renders identically; the icons come from the Font Awesome 4 range that Nerd
// Fonts bundle. The set must be selected explicitly, because a Nerd Font cannot
// be detected at runtime.
func nerdFontGlyphs() glyphs {
	return glyphs{
		junction: map[dirMask]rune{
			dirE | dirW:               '─',
			dirN | dirS:               '│',
			dirE | dirS:               '┌',
			dirS | dirW:               '┐',
			dirN | dirE:               '└',
			dirN | dirW:               '┘',
			dirN | dirS | dirE:        '├',
			dirN | dirS | dirW:        '┤',
			dirE | dirW | dirS:        '┬',
			dirE | dirW | dirN:        '┴',
			dirN | dirE | dirS | dirW: '┼',
			dirSE | dirNW:             '╲',
			dirNE | dirSW:             '╱',
			dirE:                      '─',
			dirW:                      '─',
			dirN:                      '│',
			dirS:                      '│',
			dirSE:                     '╲',
			dirNW:                     '╲',
			dirNE:                     '╱',
			dirSW:                     '╱',
		},
		fallback:          ' ',
		handleSource:      '\uf111', // fa-circle
		handleTarget:      '\uf0c8', // fa-square
		handleHover:       '\uf111',
		handleInvalid:     '\uf00d',                                        // fa-times
		markerArrow:       [4]rune{'\uf061', '\uf060', '\uf063', '\uf062'}, // fa-arrow-*
		markerArrowClosed: [4]rune{'\uf061', '\uf060', '\uf063', '\uf062'},
		markerCircle:      '\uf111',
		markerSquare:      '\uf0c8',
		markerDiamond:     '\uf0e6', // fa-diamond
		backgroundDot:     '·',
		backgroundLineH:   '─',
		backgroundLineV:   '│',
		backgroundCross:   '┼',
		controlZoomIn:     '\uf056', // fa-plus-circle
		controlZoomOut:    '\uf057', // fa-minus-circle
		controlFit:        '⤢',
		controlLock:       '\uf023', // fa-lock
		controlUnlock:     '\uf09c', // fa-unlock
		selectionH:        '╌',
		selectionV:        '╎',
		resizeCorner:      '▪',
		border:            lipgloss.RoundedBorder(),
	}
}

// glyphSetFor returns the glyph set for the given option.
func glyphSetFor(set GlyphSet) glyphs {
	switch set {
	case GlyphSetASCII:
		return asciiGlyphs()
	case GlyphSetNerdFont:
		return nerdFontGlyphs()
	default:
		return unicodeGlyphs()
	}
}

// junction returns the glyph for a direction mask.
func (g glyphs) junctionFor(mask dirMask) rune {
	if r, ok := g.junction[mask]; ok {
		return r
	}
	return g.fallback
}
