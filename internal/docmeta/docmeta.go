// Package docmeta extracts mechanically-derivable facts from Markdown
// documents — YAML front-matter scalars and relative inter-document
// links. It is the single shared parser used by both `aikata doctor`
// (link/frontmatter validation) and `aikata map` (the doc-cartography
// artifact, ADR 0044), so link and front-matter parsing cannot drift
// between the two features (docmap-design.md §6).
//
// The package reads document text only: front-matter, headings, the
// first lines, and a link regex. SkipDir inspects directory names and
// the presence of a `.git` entry; it never reads source code. That
// keeps the stack-agnostic core intact (ADR 0044 D4).
package docmeta

import (
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

// DefaultSkipDirs is the shared baseline of directory names the document
// scan never descends into: external areas (vendored dependencies, build
// outputs, VCS), generated AI-tool rule trees, and aikata-internal
// machine/scratch areas. Both `aikata doctor` (validation walk) and
// `aikata map` (cartography scan) use this one set so the surface they
// consider cannot drift apart.
//
// `.aikata` is skipped so the doc map never catalogs its own output
// (docmap.{yaml,md}) and doctor never flags the generated, frontmatter-
// free docmap.md. `dist` holds first-party distribution payloads
// (skill/plugin Markdown) validated by the repolint distribution tests,
// not by doctor; `testdata` holds golden fixtures.
var DefaultSkipDirs = map[string]struct{}{
	".git": {}, "node_modules": {}, "build": {}, "dist": {},
	".dart_tool": {}, ".next": {}, "vendor": {}, ".turbo": {},
	".cursor": {}, ".github": {}, "testdata": {}, ".remember": {},
	".serena": {}, ".aikata-proposed": {}, ".aikata": {},
}

// DefaultSkipFiles names individual *.md leaves the scan always skips:
// generated AI-tool artifacts that carry no front-matter by design.
var DefaultSkipFiles = map[string]struct{}{
	"CLAUDE.md": {}, "GEMINI.md": {},
}

// SkipDir reports whether a directory walk should prune dirPath.
// name is the directory's base name; walkRoot is the scan root and is
// never treated as a nested VCS checkout even if it contains `.git`.
//
// A directory is skipped when its name is in DefaultSkipDirs, or when it
// is a nested VCS root (a `.git` file or directory — git worktrees use
// a file). Callers must use this helper rather than reading
// DefaultSkipDirs alone, so doctor and map cannot drift (#155).
func SkipDir(name, dirPath, walkRoot string) bool {
	if _, skip := DefaultSkipDirs[name]; skip {
		return true
	}
	if filepath.Clean(dirPath) == filepath.Clean(walkRoot) {
		return false
	}
	_, err := os.Lstat(filepath.Join(dirPath, ".git"))
	return err == nil
}

// ParseFrontmatter extracts the YAML front-matter block delimited by
// `---` lines at the very start of body. Returns the lines (without the
// fences) and the byte offset where the body proper begins. If the file
// has no front-matter, lines is nil and offset is 0.
func ParseFrontmatter(body []byte) (lines []string, offset int) {
	text := string(body)
	if !strings.HasPrefix(text, "---\n") && !strings.HasPrefix(text, "---\r\n") {
		return nil, 0
	}
	// Find the closing `---` line.
	rest := text[len("---\n"):]
	if strings.HasPrefix(text, "---\r\n") {
		rest = text[len("---\r\n"):]
	}
	end := strings.Index(rest, "\n---\n")
	if end < 0 {
		// Also accept `\n---` at EOF.
		if i := strings.Index(rest, "\n---"); i >= 0 && i+len("\n---") == len(rest) {
			end = i
		} else {
			return nil, 0
		}
	}
	fm := rest[:end]
	for _, ln := range strings.Split(fm, "\n") {
		lines = append(lines, strings.TrimRight(ln, "\r"))
	}
	// Offset points just past the closing fence.
	closer := "\n---\n"
	if !strings.Contains(rest, closer) {
		closer = "\n---"
	}
	offset = len("---\n") + end + len(closer)
	return lines, offset
}

// FrontmatterValue returns the value associated with key in the parsed
// front-matter lines. Only top-level scalar keys are supported (which is
// all aikata uses for required keys). The returned line is 1-based and
// already offset by the opening `---` fence, matching the source line in
// the original document.
func FrontmatterValue(lines []string, key string) (value string, line int, ok bool) {
	prefix := key + ":"
	for i, ln := range lines {
		trimmed := strings.TrimLeft(ln, " \t")
		if !strings.HasPrefix(trimmed, prefix) {
			continue
		}
		v := strings.TrimSpace(trimmed[len(prefix):])
		v = strings.Trim(v, `"'`)
		return v, i + 2, true // +1 frontmatter offset, +1 1-based
	}
	return "", 0, false
}

// linkRE matches Markdown links of the form [text](destination). A
// destination may hold one level of balanced parentheses.
var linkRE = regexp.MustCompile(`\[[^\]]*\]\(((?:[^()]|\([^()]*\))+)\)`)

// linkTitleRE matches the optional title after a link destination.
var linkTitleRE = regexp.MustCompile(`\s+(?:"[^"]*"|'[^']*')$`)

// urlRE matches destinations that name no file in the project: a URL
// scheme (https:, mailto:) or a protocol-relative URL.
var urlRE = regexp.MustCompile(`^(?:[A-Za-z][A-Za-z0-9+.-]+:|//)`)

// Link is one Markdown link to a file in the project.
type Link struct {
	// Raw is the text exactly as written inside the parentheses,
	// suitable for echoing in a diagnostic ("broken link: ...").
	Raw string
	// Target is the slash-form path without title, URL fragment, query,
	// percent-encoding, or leading "./". Use Resolve to get a path from
	// the project root.
	Target string
	// Line is the 1-based line number of the link in the document body.
	Line int
}

// Resolve returns the project-relative slash path the link points to when
// it is written in the document at fromRel. A target that starts with "/"
// counts from the project root, as GitHub renders it.
func (l Link) Resolve(fromRel string) string {
	if rooted, ok := strings.CutPrefix(l.Target, "/"); ok {
		return path.Clean(rooted)
	}
	return path.Join(path.Dir(fromRel), l.Target)
}

// ExtractLinks returns every link to a project file in body, in source
// order. It leaves out URLs, links to a heading in the same document, and
// links in code.
func ExtractLinks(body []byte) []Link {
	var links []Link
	for i, line := range strings.Split(BlankCode(string(body)), "\n") {
		for _, m := range linkRE.FindAllStringSubmatch(line, -1) {
			if target := linkTarget(m[1]); target != "" {
				links = append(links, Link{Raw: m[1], Target: target, Line: i + 1})
			}
		}
	}
	return links
}

// linkTarget returns the path a link destination names, or "" when it
// names no project file.
func linkTarget(raw string) string {
	target := linkTitleRE.ReplaceAllString(strings.TrimSpace(raw), "")
	if inner, ok := strings.CutPrefix(target, "<"); ok {
		target = strings.TrimSuffix(inner, ">")
	}
	if urlRE.MatchString(target) {
		return ""
	}
	if i := strings.IndexAny(target, "#?"); i >= 0 {
		target = target[:i]
	}
	if decoded, err := url.PathUnescape(target); err == nil {
		target = decoded
	}
	return strings.TrimPrefix(strings.TrimSpace(target), "./")
}
