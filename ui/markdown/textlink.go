package markdown

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// TextSpan is a byte range of a paragraph's text, as Options.FindLinks
// finds it.
type TextSpan struct{ Start, End int }

// askedLink is a reading Options.TextLink was asked about, and where it
// leads, "" when nowhere.
type askedLink struct{ text, dest string }

// textLinkRun is a link found in a paragraph: its runes, where it goes and
// its color.
type textLinkRun struct {
	from, to int
	dest     string
	color    Color
}

// opaqueRune stands, in the text FindLinks reads, for what no link takes in.
const opaqueRune = '\uFFFC'

// linksText reports whether FindLinks and TextLink are both set.
func (o *Options) linksText() bool { return o.FindLinks != nil && o.TextLink != nil }

// linkableText is the text of p as it shows, rune for rune, for FindLinks.
func (p *para) linkableText() string {
	var b strings.Builder
	at, next := 0, 0
	for i := range p.pieces {
		pc := &p.pieces[i]
		for _, sp := range pc.spans {
			for _, r := range sp.Text {
				for next < len(p.opaque) && at >= p.opaque[next][1] {
					next++
				}
				switch {
				case pc.link < -1:
					r = ' ' // a footnote's number, no part of a word
				case pc.link >= 0 || pc.token != nil || next < len(p.opaque) && at >= p.opaque[next][0]:
					r = opaqueRune
				}
				b.WriteRune(r)
				at++
			}
		}
	}
	return b.String()
}

// findTextLinks asks Options.FindLinks and TextLink about the text of p,
// keeping the links in sb.links and what was asked in asked.
func (sb *spanBuilder) findTextLinks(p *para, asked []askedLink) []askedLink {
	text := p.linkableText()
	groups := slices.Clone(sb.findLinks(text))
	slices.SortStableFunc(groups, func(a, b []TextSpan) int { return firstStart(a) - firstStart(b) })
	end := 0
	for _, readings := range groups {
		if sb.writing && stillWritten(text, readings) {
			continue
		}
		for _, s := range readings {
			if s.Start < end || s.Start >= s.End || s.End > len(text) || touchesOpaque(text, s) {
				continue
			}
			word := text[s.Start:s.End]
			dest, ok := sb.textLink(word)
			if !ok {
				dest = ""
			}
			asked = append(asked, askedLink{word, dest})
			if dest == "" {
				continue
			}
			from := utf8.RuneCountInString(text[:s.Start])
			sb.links = append(sb.links, textLinkRun{from: from, to: from + utf8.RuneCountInString(word), dest: dest})
			end = s.End
			break
		}
	}
	return asked
}

func firstStart(readings []TextSpan) int {
	if len(readings) == 0 {
		return 0
	}
	return readings[0].Start
}

// touchesOpaque reports whether s takes in, or runs up against, what no
// link takes in: a word going on into code is not the word before it.
func touchesOpaque(text string, s TextSpan) bool {
	if strings.ContainsRune(text[s.Start:s.End], opaqueRune) {
		return true
	}
	before, _ := utf8.DecodeLastRuneInString(text[:s.Start])
	after, _ := utf8.DecodeRuneInString(text[s.End:])
	return before == opaqueRune || after == opaqueRune
}

// stillWritten reports whether a place found at the end of text still being
// written may grow: nothing but ASCII other than spaces follows it.
func stillWritten(text string, readings []TextSpan) bool {
	end := 0
	for _, s := range readings {
		end = max(end, s.End)
	}
	return end <= len(text) && !strings.ContainsFunc(text[end:], func(r rune) bool { return unicode.IsSpace(r) || r >= utf8.RuneSelf })
}

// addLinked adds plain text cut where the links found in the paragraph
// start and end, those within them as links.
func (sb *spanBuilder) addLinked(text string, src, end int, exact bool, s spanStyle) {
	for text != "" {
		at := sb.p.runes
		k, _ := slices.BinarySearchFunc(sb.links, at, func(l textLinkRun, at int) int {
			if l.to <= at {
				return -1
			}
			return 1
		})
		n, inside := len(text), false
		if k < len(sb.links) {
			l := sb.links[k]
			inside = at >= l.from
			stop := l.from
			if inside {
				stop = l.to
			}
			n = runeBytes(text, stop-at)
		}
		partEnd := end
		if exact && n < len(text) {
			partEnd = src + n
		}
		cs := s
		if inside {
			sb.linkRun = k + 1
			cs.inLink, cs.color = true, sb.links[k].color
		}
		sb.addRun(text[:n], src, partEnd, exact, cs, -1)
		sb.linkRun = 0
		text = text[n:]
		if exact {
			src += n
		}
	}
}

// endsInSpace reports whether src ends in a space or a line's end, its
// last word written.
func endsInSpace(src string) bool {
	r, _ := utf8.DecodeLastRuneInString(src)
	return unicode.IsSpace(r)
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
