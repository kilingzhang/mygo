package markdown

import (
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui/markdown/parser"
)

// Found is a part of a paragraph's text that Options.Find shows as more
// than text: the bytes [Start, End) of it.
type Found struct {
	Start, End int
	// Dest, when set, makes the part a link there, as LinkIcon, LinkColor,
	// Preview, LinkMenu and OnLink know links by where they go.
	Dest string
	// Object, when set, shows in place of the part, which it copies as.
	Object *InlineObject
}

// findRev returns what FindRev says, 0 without it.
func (o *Options) findRev() int {
	if o == nil || o.FindRev == nil {
		return 0
	}
	return o.FindRev()
}

// opaqueRune stands, in the text Find reads, for what is no text of its
// own: links, code, math and other objects.
const opaqueRune = '\uFFFC'

// foundRun is a Found in the runes of the paragraph's text.
type foundRun struct {
	from, to int
	Found
}

// findIn asks Options.Find about the text of the paragraph just built,
// and reports whether it found something to build it with.
func (sb *spanBuilder) findIn() bool {
	text := sb.scan.String()
	found := sb.find(text)
	sb.found = sb.found[:0]
	end, at, runes := 0, 0, 0
	for _, f := range slices.SortedStableFunc(slices.Values(found), func(a, b Found) int { return a.Start - b.Start }) {
		if f.Start < end || f.Start >= f.End || f.End > len(text) || f.Dest == "" && f.Object == nil ||
			!utf8.RuneStart(text[f.Start]) || f.End < len(text) && !utf8.RuneStart(text[f.End]) ||
			strings.ContainsRune(text[f.Start:f.End], opaqueRune) {
			continue
		}
		runes += utf8.RuneCountInString(text[at:f.Start])
		n := utf8.RuneCountInString(text[f.Start:f.End])
		sb.found = append(sb.found, foundRun{runes, runes + n, f})
		runes, at, end = runes+n, f.End, f.End
	}
	return len(sb.found) > 0
}

// addFound adds text of a paragraph Find found something in, cut where
// what it found starts and ends.
func (sb *spanBuilder) addFound(text string, src, end int, exact bool, s spanStyle) {
	for text != "" {
		k, _ := slices.BinarySearchFunc(sb.found, sb.at, func(f foundRun, at int) int {
			if f.to <= at {
				return -1
			}
			return 1
		})
		n, inside, whole := len(text), false, false
		if k < len(sb.found) {
			f := &sb.found[k]
			inside = sb.at >= f.from
			stop := f.from
			if inside {
				stop = f.to
			}
			left := stop - sb.at
			n = runeBytes(text, left)
			whole = inside && sb.at == f.from && utf8.RuneCountInString(text[:n]) == left
		}
		partEnd := end
		if exact && n < len(text) {
			partEnd = src + n
		}
		part := text[:n]
		switch {
		case !inside:
			sb.addFading(part, src, partEnd, exact, s)
		case whole && sb.found[k].Object != nil:
			o := *sb.found[k].Object
			if dest := sb.found[k].Dest; dest != "" {
				cs := s
				cs.inLink = true
				sb.inLink(&parser.Inline{Kind: parser.Link, Dest: dest, Start: src, End: partEnd, Auto: true}, dest, func() {
					sb.addObject(o, src, partEnd, cs, sb.objectSize(cs))
				})
			} else {
				sb.addObject(o, src, partEnd, s, sb.objectSize(s))
			}
		case sb.found[k].Dest != "":
			dest := sb.found[k].Dest
			cs := s
			cs.inLink, cs.color = true, sb.colorLink(dest)
			in := parser.Inline{Kind: parser.Link, Dest: dest, Start: src, End: partEnd, Auto: true}
			sb.inLink(&in, dest, func() {
				if sb.at == sb.found[k].from {
					sb.addLinkIcon(&in, cs)
				}
				sb.addFading(part, src, partEnd, exact, cs)
			})
		default:
			sb.addFading(part, src, partEnd, exact, s)
		}
		sb.at += utf8.RuneCountInString(part)
		text = text[n:]
		if exact {
			src += n
		}
	}
}

// runeBytes returns the length of the first n runes of s, or all of it.
func runeBytes(s string, n int) int {
	for i := range s {
		if n == 0 {
			return i
		}
		n--
	}
	return len(s)
}
