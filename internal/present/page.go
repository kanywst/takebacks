package present

import (
	"strings"

	"github.com/kanywst/takebacks/internal/safe"
)

const (
	pageWidth = 80
	// A label starts at column 3 and its text at column 11.
	labelIndent = "  "
	textIndent  = "          "
	textWidth   = 69 // the texts of the mockups end at column 79
)

// line is one entry of a row. Only text is broken when it is too long. Commands
// and links stay whole, so that they can be copied.
type line struct {
	text  safe.Text
	whole bool
}

func text(s string) line { return line{text: safe.Make(s)} }

func commandOrLink(s string) line { return line{text: safe.Make(s), whole: true} }

// page collects the output. Everything but labels and indents is safe text.
type page struct {
	out strings.Builder
}

func (p *page) write(s safe.Text) { p.out.WriteString(s.String()) }

func (p *page) end() { p.out.WriteByte('\n') }

// paragraph writes a text that goes on with an indent of 2 when it is too long.
func (p *page) paragraph(s safe.Text) {
	for i, piece := range wrap(s, pageWidth, pageWidth-len(labelIndent)) {
		if i > 0 {
			p.out.WriteString(labelIndent)
		}
		p.write(piece)
		p.end()
	}
}

// row writes a label with its lines. A line without text is an empty line.
func (p *page) row(label string, lines []line) {
	indent := labelIndent + label + strings.Repeat(" ", len(textIndent)-len(labelIndent)-len(label))
	for _, l := range lines {
		pieces := []safe.Text{l.text}
		if !l.whole {
			pieces = wrap(l.text, textWidth, textWidth)
		}
		for _, piece := range pieces {
			if piece.String() != "" {
				p.out.WriteString(indent)
				p.write(piece)
				indent = textIndent
			}
			p.end()
		}
	}
}

// wrap breaks a text between words. A word that is too long stays whole.
func wrap(s safe.Text, first, others int) []safe.Text {
	words := strings.Split(s.String(), " ")
	pieces := []string{words[0]}
	width, limit := safe.Width(words[0]), first
	for _, word := range words[1:] {
		last := len(pieces) - 1
		if width += 1 + safe.Width(word); width > limit {
			pieces = append(pieces, word)
			width, limit = safe.Width(word), others
		} else {
			pieces[last] += " " + word
		}
	}
	made := make([]safe.Text, len(pieces))
	for i, piece := range pieces {
		made[i] = safe.Make(strings.TrimRight(piece, " "))
	}
	return made
}
