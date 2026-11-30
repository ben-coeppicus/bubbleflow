package render

import (
	"math"

	uv "github.com/charmbracelet/ultraviolet"

	"github.com/ben-coeppicus/bubbleflow/core"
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

// opposite returns the mask pointing the other way.
func (m dirMask) opposite() dirMask {
	switch m {
	case dirN:
		return dirS
	case dirS:
		return dirN
	case dirE:
		return dirW
	case dirW:
		return dirE
	case dirNE:
		return dirSW
	case dirSW:
		return dirNE
	case dirNW:
		return dirSE
	case dirSE:
		return dirNW
	}
	return m
}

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

// unicodeGlyphs is the default set: Unicode box-drawing characters.
var unicodeGlyphs = glyphs{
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
}

// asciiGlyphs is the fallback set for terminals that mangle Unicode.
var asciiGlyphs = glyphs{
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
}

// nerdFontGlyphs uses Nerd Font icons for the handles and the markers.
//
// The junctions are the ordinary box-drawing characters, which a Nerd Font
// renders identically; the icons come from the Font Awesome 4 range that Nerd
// Fonts bundle. The set must be selected explicitly, because a Nerd Font cannot
// be detected at runtime.
var nerdFontGlyphs = glyphs{
	junction: map[dirMask]rune{
		dirE | dirW:               '\u2500',
		dirN | dirS:               '\u2502',
		dirE | dirS:               '\u250c',
		dirS | dirW:               '\u2510',
		dirN | dirE:               '\u2514',
		dirN | dirW:               '\u2518',
		dirN | dirS | dirE:        '\u251c',
		dirN | dirS | dirW:        '\u2524',
		dirE | dirW | dirS:        '\u252c',
		dirE | dirW | dirN:        '\u2534',
		dirN | dirE | dirS | dirW: '\u253c',
		dirSE | dirNW:             '\u2572',
		dirNE | dirSW:             '\u2571',
		dirE:                      '\u2500',
		dirW:                      '\u2500',
		dirN:                      '\u2502',
		dirS:                      '\u2502',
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
	markerDiamond:     '\uf111',
	backgroundDot:     '\u00b7',
	backgroundLineH:   '\u2500',
	backgroundLineV:   '\u2502',
}

// glyphSetFor returns the glyph set for the given option.
func glyphSetFor(set core.GlyphSet) glyphs {
	switch set {
	case core.GlyphSetASCII:
		return asciiGlyphs
	case core.GlyphSetNerdFont:
		return nerdFontGlyphs
	default:
		return unicodeGlyphs
	}
}

// junction returns the glyph for a direction mask.
func (g glyphs) junction_(mask dirMask) rune {
	if r, ok := g.junction[mask]; ok {
		return r
	}
	return g.fallback
}

// cellFor returns the cell for a direction mask.
func (g glyphs) cellFor(mask dirMask, style uv.Style) *uv.Cell {
	return cell(g.junction_(mask), style)
}
