package text

import (
	"bytes"
	"html"
	"strings"
)

// These leave nothing behind, not even a space.
var insideALine = setOf("a abbr b bdi bdo cite code data dfn em font i kbd mark q samp small span strong sub sup time tt u var wbr")

// Nobody sees what these contain, and nothing in them is a tag. The first closing
// tag ends them.
//
// Two rare forms are read in another way than in browsers. In a script, a comment
// with a script of its own ends at the first closing tag, so too much of the
// script can be seen. In an svg inside a template, <title/> hides what follows,
// which can only turn the check red.
var withoutTags = setOf("script style title noscript iframe noembed noframes")

// With these, everything up to their own closing tag does not count. What is
// struck out is no longer what the vendor says.
var hides = setOf("template svg s strike del")

func setOf(names string) map[string]bool {
	set := map[string]bool{}
	for name := range strings.FieldsSeq(names) {
		set[name] = true
	}
	return set
}

// Read gives the text of a page that a reader sees, in its plain form. The bytes
// have to be valid UTF-8.
func Read(page []byte) string {
	r := reader{page: page}
	r.text.Grow(len(page))
	r.readPage()
	return Plain(html.UnescapeString(r.text.String()))
}

// reader goes through a page once and never back. When the end of something is
// looked for and is not there, the rest of the page does not count.
type reader struct {
	page []byte
	at   int
	text strings.Builder

	// The outermost of hides that is open, and how many of this name are.
	hidden string
	open   int
}

func (r *reader) readPage() {
	for {
		length := bytes.IndexByte(r.page[r.at:], '<')
		if length < 0 {
			r.write(r.page[r.at:])
			return
		}
		r.write(r.page[r.at : r.at+length])
		r.at += length
		if !r.readMark() {
			return
		}
	}
}

func (r *reader) write(piece []byte) {
	if r.hidden == "" {
		r.text.Write(piece)
	}
}

// readMark reads what starts with <. It gives false when that has no end.
func (r *reader) readMark() bool {
	rest := r.page[r.at:]
	switch {
	case bytes.HasPrefix(rest, []byte("<!--")):
		r.at += len("<!") // <!--> is a whole comment, as in browsers
		return r.jumpBehind("-->")
	case r.hidden == "svg" && bytes.HasPrefix(rest, []byte("<![CDATA[")):
		// Inside svg, this is text up to its own end, and a tag in it is none.
		return r.jumpBehind("]]>")
	case len(rest) > 1 && (rest[1] == '!' || rest[1] == '?'):
		r.write([]byte(" "))
		return r.jumpBehind(">")
	case len(rest) > 1 && isLetter(rest[1]):
		r.at++
		return r.readOpening()
	case len(rest) > 2 && rest[1] == '/' && isLetter(rest[2]):
		r.at += len("</")
		return r.readClosing()
	case len(rest) > 2 && rest[1] == '/':
		return r.jumpBehind(">") // browsers make a comment of it
	}
	r.write(rest[:1])
	r.at++
	return true
}

func (r *reader) jumpBehind(end string) bool {
	length := bytes.Index(r.page[r.at:], []byte(end))
	if length < 0 {
		return false
	}
	r.at += length + len(end)
	return true
}

func (r *reader) readOpening() bool {
	name := r.readName()
	closesItself, ends := r.jumpBehindTag()
	if !ends {
		return false
	}
	// Only svg and what is inside it can close itself. Elsewhere the slash means
	// nothing.
	if closesItself && (r.hidden == "svg" || r.hidden == "" && name == "svg") {
		return true
	}
	switch {
	case withoutTags[name]:
		return r.jumpBehindClosing(name)
	case r.hidden == "" && hides[name]:
		r.hidden, r.open = name, 1
	case r.hidden == name:
		r.open++
	default:
		r.writeTag(name)
	}
	return true
}

func (r *reader) readClosing() bool {
	name := r.readName()
	if _, ends := r.jumpBehindTag(); !ends {
		return false
	}
	if r.hidden != name {
		r.writeTag(name)
		return true
	}
	if r.open--; r.open == 0 {
		r.hidden = ""
	}
	return true
}

func (r *reader) writeTag(name string) {
	if !insideALine[name] {
		r.write([]byte(" "))
	}
}

// readName reads the name of a tag, in small letters.
func (r *reader) readName() string {
	start := r.at
	for r.at < len(r.page) && !endsName(r.page[r.at]) {
		r.at++
	}
	return string(bytes.Map(small, r.page[start:r.at]))
}

// jumpBehindClosing leaves out everything up to the closing tag of a name.
func (r *reader) jumpBehindClosing(name string) bool {
	for r.jumpBehind("</") {
		end := r.at + len(name)
		if end >= len(r.page) || !endsName(r.page[end]) || string(bytes.Map(small, r.page[r.at:end])) != name {
			continue
		}
		r.at = end
		_, ends := r.jumpBehindTag()
		return ends
	}
	return false
}

// jumpBehindTag goes on behind the > that ends a tag, starting behind its name.
// As in browsers, a quote mark hides a > only when it stands right behind a =
// that follows the name of an attribute. closesItself is true for a tag such as
// <svg/>, but not for <svg width=1/>, where the slash belongs to the value.
func (r *reader) jumpBehindTag() (closesItself, ends bool) {
	const (
		beforeName = iota
		inName
		afterName
		beforeValue
		inValue
	)
	state := beforeName
	for ; r.at < len(r.page); r.at++ {
		c := r.page[r.at]
		switch {
		case c == '>':
			closesItself = r.page[r.at-1] == '/' && state == beforeName
			r.at++
			return closesItself, true
		case state == beforeValue && (c == '"' || c == '\''):
			r.at++
			length := bytes.IndexByte(r.page[r.at:], c)
			if length < 0 {
				return false, false
			}
			r.at += length // the loop goes on behind the second mark
			state = beforeName
		case state == beforeValue && !isSpace(c):
			state = inValue
		case state == inValue && isSpace(c):
			state = beforeName
		case state == beforeValue || state == inValue:
			// A space in front of the value, or one more sign of it.
		case c == '/':
			state = beforeName
		case c == '=' && state != beforeName:
			state = beforeValue
		case !isSpace(c):
			state = inName
		case state == inName:
			state = afterName
		}
	}
	return false, false
}

func isLetter(c byte) bool { return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' }

func isSpace(c byte) bool { return c == ' ' || c == '\t' || c == '\n' || c == '\f' || c == '\r' }

func endsName(c byte) bool { return isSpace(c) || c == '/' || c == '>' }

// small changes only the letters that HTML knows. Another one, such as the sign
// for Kelvin, must not turn into a k.
func small(r rune) rune {
	if 'A' <= r && r <= 'Z' {
		return r + 'a' - 'A'
	}
	return r
}
