// Package managed provides the idempotent block-marker writer for
// project-owned generic files that aikata only contributes a small
// section of (today `.gitignore`; future targets tracked in ADR 0018).
//
// The writer never rewrites the whole file. Instead it appends or
// refreshes a clearly-marked aikata-owned block while preserving
// every user-owned byte outside the block, and moving lines that a user
// added inside it to below it (ADR 0056). See
// docs/adr/0018-managed-append-for-project-owned-files.md for the
// contract and Q-INTEROP-04 for the historical leading position.
package managed

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/shigindo-inc/aikata/internal/config"
)

// Block marker text. Once shipped these strings are effectively
// permanent — users will end up with the markers in their files. Any
// future change has to migrate every existing aikata project's
// `.gitignore`. The `>>> ... <<<` shape mirrors the well-known
// conda-init / shell-init convention so the visual signal travels.
const (
	BlockStart = "# >>> aikata managed >>>"
	BlockEnd   = "# <<< aikata managed <<<"
)

// Merged is the outcome of ApplyBlock.
type Merged struct {
	Content []byte
	// Moved lists the lines that were inside the old block and now stand
	// below the new one, in their order.
	Moved []string
}

// ApplyBlock returns the new contents of a file after merging the
// aikata-managed block. Behaviour:
//
//   - If existing has a complete BlockStart…BlockEnd pair, the body
//     between the markers is replaced with newBlock (the markers
//     themselves are re-emitted from the constants above so a stale
//     marker line gets normalised). Lines of the old body that newBlock
//     does not contain move below the block, unless recordedHash proves
//     that nobody edited the old body (ADR 0056).
//   - If existing has no marker pair, a fresh block (markers +
//     newBlock) is appended at EOF, separated by a single blank line
//     from any preceding non-empty content.
//   - If existing is empty, the content is just the block.
//
// recordedHash is the manifest hash of the body aikata wrote last, or ""
// when there is none.
//
// The newBlock argument must NOT include the markers — callers pass
// the body they want managed, and ApplyBlock owns the framing.
//
// Errors are reserved for malformed input (e.g. a start marker
// without a matching end). Idempotency: running ApplyBlock twice
// with the same newBlock produces byte-identical output the second
// time.
func ApplyBlock(existing, newBlock []byte, recordedHash string) (Merged, error) {
	startIdx, endIdx, err := findMarkers(existing)
	if err != nil {
		return Merged{}, err
	}

	framed := frameBlock(newBlock)

	if startIdx < 0 {
		// No existing block: append at EOF.
		if len(existing) == 0 {
			return Merged{Content: framed}, nil
		}
		var buf bytes.Buffer
		buf.Write(existing)
		// Ensure exactly one blank line between user content and our
		// block. Existing content might end without a newline, with
		// one newline, or with multiple — normalise to one trailing
		// newline before adding the blank-line separator.
		if !bytes.HasSuffix(existing, []byte("\n")) {
			buf.WriteByte('\n')
		}
		buf.WriteByte('\n')
		buf.Write(framed)
		return Merged{Content: buf.Bytes()}, nil
	}

	var moved []string
	if oldBody := blockBody(existing[startIdx:endIdx]); config.HashContent(oldBody) != recordedHash {
		moved = linesMissingFrom(newBlock, oldBody)
	}

	var buf bytes.Buffer
	buf.Write(existing[:startIdx])
	buf.Write(framed)
	if len(moved) > 0 {
		buf.WriteString("\n" + strings.Join(moved, "\n") + "\n")
	}
	// Blank lines that followed the old block are dropped, so successive
	// ApplyBlock calls don't accumulate them.
	if tail := bytes.TrimLeft(existing[endIdx:], "\n"); len(tail) > 0 {
		buf.WriteByte('\n')
		buf.Write(tail)
	}
	return Merged{Content: buf.Bytes(), Moved: moved}, nil
}

// MovedNote tells the user which lines of rel moved out of the block. The
// wording fits a dry run too.
func MovedNote(rel string, moved []string) string {
	return fmt.Sprintf("%s: %d line(s) inside the aikata block move below it, because aikata replaces the block:\n    %s",
		rel, len(moved), strings.Join(moved, "\n    "))
}

// BlockBody returns what stands between the markers in existing, in the
// form the manifest hashes. ok is false when there is no complete block.
func BlockBody(existing []byte) (body []byte, ok bool) {
	startIdx, endIdx, err := findMarkers(existing)
	if err != nil || startIdx < 0 {
		return nil, false
	}
	return blockBody(existing[startIdx:endIdx]), true
}

// blockBody strips the two marker lines from framed. Line endings become
// LF, because a checkout with CRLF must still match the recorded hash.
func blockBody(framed []byte) []byte {
	framed = bytes.ReplaceAll(framed, []byte("\r\n"), []byte("\n"))
	start := bytes.IndexByte(framed, '\n') + 1
	end := bytes.LastIndexByte(framed, '\n') + 1
	return framed[start:end]
}

// linesMissingFrom returns the non-blank lines of body that block does not
// contain.
func linesMissingFrom(block, body []byte) []string {
	known := make(map[string]bool)
	for _, line := range strings.Split(string(block), "\n") {
		known[line] = true
	}
	var missing []string
	for _, line := range strings.Split(string(body), "\n") {
		if strings.TrimSpace(line) != "" && !known[line] {
			missing = append(missing, line)
		}
	}
	return missing
}

// HasBlock reports whether existing contains a complete aikata
// managed block. Useful for one-shot detection without copying.
func HasBlock(existing []byte) bool {
	startIdx, endIdx, err := findMarkers(existing)
	return err == nil && startIdx >= 0 && endIdx > startIdx
}

// Frame wraps body in the aikata managed-block markers and returns the
// standalone framed block — the canonical on-disk representation a
// managed-append file always carries (the form a fresh `aikata init`
// writes, ADR 0038). Equivalent to ApplyBlock against empty existing
// content, exposed as a name so callers need not pass a nil slice to
// express "no user content yet".
func Frame(body []byte) []byte {
	return frameBlock(body)
}

// appendPaths is the set of project-owned generic files aikata manages
// through a marker block (ADR 0018), at BOTH init and sync time
// (ADR 0038). It is intentionally tiny and line-oriented. Prose files
// (CONTRIBUTING.md, SECURITY.md, …) are deliberately NOT here:
// splicing a managed block into prose was rejected (Q-INTEROP-04 (b))
// because prose merge is context-sensitive and it reintroduces the
// ownership drift ADR 0037 pushed back against. Those stay
// create-if-missing one-shot scaffolds (write discipline #4,
// ARCHITECTURE §3.4).
var appendPaths = map[string]struct{}{
	".gitignore": {},
}

// IsAppendPath reports whether rel — a slash-form path relative to the
// project root — is managed via the marker block. Shared by
// internal/scaffold (init) and internal/sync so the two stay in
// lockstep (ADR 0038).
func IsAppendPath(rel string) bool {
	_, ok := appendPaths[rel]
	return ok
}

// frameBlock wraps newBlock with the marker lines. The block is
// always terminated by a newline so consecutive ApplyBlock calls
// produce stable framing.
func frameBlock(newBlock []byte) []byte {
	var buf bytes.Buffer
	buf.WriteString(BlockStart)
	buf.WriteByte('\n')
	buf.Write(newBlock)
	if !bytes.HasSuffix(newBlock, []byte("\n")) {
		buf.WriteByte('\n')
	}
	buf.WriteString(BlockEnd)
	buf.WriteByte('\n')
	return buf.Bytes()
}

// findMarkers locates the start and end marker line positions in
// existing. Returns (startIdx, endIdx, error):
//   - startIdx points at the byte immediately before the start
//     marker line (i.e. the byte after the preceding newline, or 0
//     when the marker is at the file start).
//   - endIdx points at the byte immediately AFTER the end marker
//     line's text (before the optional trailing newline).
//   - When no markers are present, both indices are -1 and err is nil.
//   - A start without an end (or two starts) returns an error so
//     callers don't silently corrupt the file.
func findMarkers(existing []byte) (int, int, error) {
	startMarker := []byte(BlockStart)
	endMarker := []byte(BlockEnd)

	// Walk line by line so an embedded marker in user content (e.g.
	// a comment inside another tool's section) does not match. A
	// marker counts only when it is the entire trimmed line.
	startLineStart := -1
	endLineStart := -1
	i := 0
	for i < len(existing) {
		// Find the end of this line.
		j := bytes.IndexByte(existing[i:], '\n')
		var lineEnd int
		if j < 0 {
			lineEnd = len(existing)
		} else {
			lineEnd = i + j
		}
		line := bytes.TrimSpace(existing[i:lineEnd])
		switch {
		case bytes.Equal(line, startMarker):
			if startLineStart >= 0 {
				return -1, -1, fmt.Errorf("managed: duplicate start marker at byte %d (first at %d)", i, startLineStart)
			}
			startLineStart = i
		case bytes.Equal(line, endMarker):
			if startLineStart < 0 {
				return -1, -1, fmt.Errorf("managed: end marker at byte %d without a matching start", i)
			}
			endLineStart = lineEnd
		}
		if endLineStart >= 0 {
			return startLineStart, endLineStart, nil
		}
		if j < 0 {
			break
		}
		i = lineEnd + 1
	}
	if startLineStart >= 0 && endLineStart < 0 {
		return -1, -1, fmt.Errorf("managed: start marker at byte %d without a matching end", startLineStart)
	}
	return -1, -1, nil
}
