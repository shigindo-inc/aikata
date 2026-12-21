// Package textmerge merges two edits of one text line by line, as
// `git merge-file` does. It exists so that `aikata sync` needs no git: a
// project may be a plain folder.
package textmerge

import (
	"slices"
	"strings"
)

// Labels are the marker lines that name the three sides of a conflict.
type Labels struct{ Ours, Base, Theirs string }

const separator = "=======\n"

// Merge applies to ours the changes that lead from base to theirs. Changes
// to different places are combined. Where both sides changed the same or
// touching lines in different ways, the result holds all three versions
// between marker lines. conflicts counts those places.
func Merge(ours, base, theirs string, labels Labels) (merged string, conflicts int) {
	o, b, t := splitLines(ours), splitLines(base), splitLines(theirs)
	inOurs, inTheirs := matchLines(b, o), matchLines(b, t)

	var out lineWriter
	oi, bi, ti := 0, 0, 0
	mergeUpTo := func(oEnd, bEnd, tEnd int) {
		oPart, bPart, tPart := o[oi:oEnd], b[bi:bEnd], t[ti:tEnd]
		switch {
		case slices.Equal(tPart, bPart), slices.Equal(oPart, tPart):
			out.write(oPart...)
		case slices.Equal(oPart, bPart):
			out.write(tPart...)
		default:
			conflicts++
			out.write(labels.Ours + "\n")
			out.write(oPart...)
			out.write(labels.Base + "\n")
			out.write(bPart...)
			out.write(separator)
			out.write(tPart...)
			out.write(labels.Theirs + "\n")
		}
		oi, bi, ti = oEnd, bEnd, tEnd
	}
	for i, line := range b {
		if inOurs[i] < 0 || inTheirs[i] < 0 {
			continue
		}
		mergeUpTo(inOurs[i], i, inTheirs[i])
		out.write(line)
		oi, bi, ti = oi+1, bi+1, ti+1
	}
	mergeUpTo(len(o), len(b), len(t))
	return out.String(), conflicts
}

// splitLines returns the lines of s with their line endings. Only the last
// one can lack it.
func splitLines(s string) []string {
	lines := strings.SplitAfter(s, "\n")
	if last := len(lines) - 1; lines[last] == "" {
		return lines[:last]
	}
	return lines
}

// matchLines pairs the lines of a and b along a longest common subsequence.
// The result holds, for each line of a, the index of its partner in b or -1.
func matchLines(a, b []string) []int {
	// length[i][j] is the length of the sequence common to a[i:] and b[j:].
	length := make([][]int32, len(a)+1)
	for i := range length {
		length[i] = make([]int32, len(b)+1)
	}
	for i := len(a) - 1; i >= 0; i-- {
		for j := len(b) - 1; j >= 0; j-- {
			if a[i] == b[j] {
				length[i][j] = length[i+1][j+1] + 1
			} else {
				length[i][j] = max(length[i+1][j], length[i][j+1])
			}
		}
	}
	partner := make([]int, len(a))
	for i := range partner {
		partner[i] = -1
	}
	for i, j := 0, 0; i < len(a) && j < len(b); {
		switch {
		case a[i] == b[j]:
			partner[i] = j
			i, j = i+1, j+1
		case length[i+1][j] >= length[i][j+1]:
			i++
		default:
			j++
		}
	}
	return partner
}

// lineWriter joins lines. A line without an ending gets one when another
// line follows, so a file that ends without a newline cannot swallow it.
type lineWriter struct{ b strings.Builder }

func (w *lineWriter) write(lines ...string) {
	for _, line := range lines {
		if s := w.b.String(); s != "" && !strings.HasSuffix(s, "\n") {
			w.b.WriteByte('\n')
		}
		w.b.WriteString(line)
	}
}

func (w *lineWriter) String() string { return w.b.String() }
