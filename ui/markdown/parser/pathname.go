package parser

import "strings"

// maxPathName bounds how far from a run of underscores its name and its
// word are looked for, the length of a file's name, so that a long run of
// them takes linear time.
const maxPathName = 255

// inPathName reports whether the underscores at s[a:b] belong to a path's
// or a file's name (ExtPathNames): the name, between separators, has
// another run of them, and its word is a path or the name has an
// extension after them.
func inPathName(s string, a, b int) bool {
	from := a
	for from > 0 && a-from < maxPathName && !endsName(s[from-1]) {
		from--
	}
	to := b
	for to < len(s) && to-b < maxPathName && !endsName(s[to]) {
		to++
	}
	before, after := s[from:a], s[b:to]
	if !strings.Contains(before, "_") && !strings.Contains(after, "_") {
		return false
	}
	if inPathWord(s, a) {
		return true
	}
	// A file's name alone, as __init__.py: a dot and more after the last
	// underscore.
	name := s[from:to]
	rest := name[strings.LastIndexByte(name, '_')+1:]
	return len(rest) > 1 && rest[0] == '.' && isASCIILetter(rest[1])
}

// inPathWord reports whether the word around s[at] has a slash or a
// backslash, as a path does.
func inPathWord(s string, at int) bool {
	for i := at - 1; i >= 0 && at-i <= maxPathName && !isUnicodeSpaceByte(s[i]); i-- {
		if s[i] == '/' || s[i] == '\\' {
			return true
		}
	}
	for i := at; i < len(s) && i-at < maxPathName && !isUnicodeSpaceByte(s[i]); i++ {
		if s[i] == '/' || s[i] == '\\' {
			return true
		}
	}
	return false
}

// endsName reports whether c ends a name within a path: a space or a
// separator.
func endsName(c byte) bool { return c == '/' || c == '\\' || isUnicodeSpaceByte(c) }
