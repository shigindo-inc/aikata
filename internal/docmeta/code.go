package docmeta

import "strings"

// BlankCode empties fenced code blocks and code spans in a Markdown body,
// so that links and imports shown as examples are not taken for real ones.
// Line numbers and columns stay the same outside fenced blocks.
func BlankCode(body string) string {
	lines := strings.Split(body, "\n")
	fence := ""
	for i, line := range lines {
		trimmed := strings.TrimLeft(line, " ")
		if fence != "" {
			if closesFence(trimmed, fence) {
				fence = ""
			}
			lines[i] = ""
			continue
		}
		if fence = openingFence(trimmed); fence != "" {
			lines[i] = ""
			continue
		}
		lines[i] = blankCodeSpans(line)
	}
	return strings.Join(lines, "\n")
}

// openingFence returns the backtick or tilde run that opens a fenced
// code block on line, or "" when line opens none.
func openingFence(line string) string {
	for _, c := range []byte{'`', '~'} {
		n := 0
		for n < len(line) && line[n] == c {
			n++
		}
		if n >= 3 {
			return line[:n]
		}
	}
	return ""
}

// closesFence reports whether line closes a block opened by fence: a
// run of the same character at least as long, and nothing else.
func closesFence(line, fence string) bool {
	run := strings.TrimRight(line, " \t\r")
	if len(run) < len(fence) {
		return false
	}
	return strings.Trim(run, fence[:1]) == ""
}

// blankCodeSpans replaces each code span on line (a backtick run up to
// the next run of the same length) with spaces. An unmatched backtick run stays literal text.
func blankCodeSpans(line string) string {
	b := []byte(line)
	for i := 0; i < len(b); {
		if b[i] != '`' {
			i++
			continue
		}
		n := 0
		for i+n < len(b) && b[i+n] == '`' {
			n++
		}
		end := -1
		for j := i + n; j < len(b); {
			if b[j] != '`' {
				j++
				continue
			}
			m := 0
			for j+m < len(b) && b[j+m] == '`' {
				m++
			}
			if m == n {
				end = j + m
				break
			}
			j += m
		}
		if end < 0 {
			i += n
			continue
		}
		for k := i; k < end; k++ {
			b[k] = ' '
		}
		i = end
	}
	return string(b)
}
