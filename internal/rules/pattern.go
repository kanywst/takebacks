package rules

import (
	"errors"
	"slices"
	"strings"
)

// PatternPieces splits a pattern such as s3://<bucket>/<key...> into its fixed
// texts and its named parts, in order. A named part keeps its signs < and >.
func PatternPieces(pattern string) ([]string, error) {
	if pattern == "" {
		return nil, errors.New("it is empty")
	}
	var pieces []string
	for rest := pattern; rest != ""; {
		piece, err := firstPiece(rest)
		if err != nil {
			return nil, err
		}
		if err := fitsAfter(pieces, piece); err != nil {
			return nil, err
		}
		pieces = append(pieces, piece)
		rest = rest[len(piece):]
	}
	return pieces, nil
}

// PartName gives the name of a named part, and false for a fixed text.
func PartName(piece string) (name string, ok bool) {
	if !strings.HasPrefix(piece, "<") {
		return "", false
	}
	return strings.TrimSuffix(strings.Trim(piece, "<>"), "..."), true
}

// TakesRest says whether a piece is a named part such as <key...>.
func TakesRest(piece string) bool {
	return strings.HasSuffix(piece, "...>")
}

func firstPiece(text string) (string, error) {
	if text[0] != '<' {
		if start := strings.IndexByte(text, '<'); start > 0 {
			text = text[:start]
		}
		if strings.Contains(text, ">") {
			return "", errors.New("it has a > without a <")
		}
		return text, nil
	}
	end := strings.IndexByte(text, '>')
	if end < 0 {
		return "", errors.New("a named part has no end")
	}
	piece := text[:end+1]
	if name, _ := PartName(piece); name == "" || strings.ContainsAny(name, "<. ") {
		return "", errors.New("a named part has no proper name")
	}
	return piece, nil
}

// fitsAfter refuses patterns in which it would not be clear where a part ends.
func fitsAfter(before []string, piece string) error {
	if len(before) == 0 {
		return nil
	}
	last := before[len(before)-1]
	if TakesRest(last) {
		return errors.New("only the last part can take the rest")
	}
	name, isPart := PartName(piece)
	_, afterPart := PartName(last)
	switch {
	case isPart && afterPart:
		return errors.New("two named parts touch")
	case isPart && slices.ContainsFunc(before, func(b string) bool { n, ok := PartName(b); return ok && n == name }):
		return errors.New("it has the part <" + name + "> twice")
	case afterPart && piece[0] != '/' && piece[0] != ':':
		return errors.New("neither / nor : stands after a named part")
	}
	return nil
}
