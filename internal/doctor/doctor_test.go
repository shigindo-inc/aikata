package doctor

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// fixedNow is the deterministic "now" used by tests so the
// stale-updated check fires (or doesn't) predictably.
func fixedNow() time.Time {
	return time.Date(2026, time.May, 23, 12, 0, 0, 0, time.UTC)
}

// scaffoldHealthyProject writes a minimal but doctor-clean tree to dir.
// Tests build on top of this and mutate one file to assert a single
// check.
func scaffoldHealthyProject(t *testing.T, dir string) {
	t.Helper()
	files := map[string]string{
		"AGENTS.md": `---
project: sample
status: draft
version: 0.0.1
updated: 2026-05-20
audience: agent
---

# Agent rules

See [SPEC.md](./SPEC.md) and [docs/adr/0001-foo.md](./docs/adr/0001-foo.md).
`,
		"SPEC.md": `---
project: sample
status: draft
version: 0.0.1
updated: 2026-05-20
audience: [human, agent]
---

# Spec
`,
		"ARCHITECTURE.md": `---
project: sample
status: draft
version: 0.0.1
updated: 2026-05-20
audience: [human, agent]
---

# Architecture

DATABASE_URL is required.
`,
		"GLOSSARY.md": `---
project: sample
status: draft
version: 0.0.1
updated: 2026-05-20
audience: [human, agent]
---

# Glossary

## A

### agent

An LLM-driven coding assistant. AGENTS.md captures the rules.

### orphan-term

This term is only defined here.
`,
		".env.example": "DATABASE_URL=postgres://localhost/sample\n",
		"docs/adr/0001-foo.md": `---
project: sample
status: draft
version: 0.0.1
updated: 2026-05-20
audience: [human, agent]
---

# ADR 0001 — Foo

- **Status**: Accepted
`,
	}
	for rel, body := range files {
		full := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", full, err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatalf("write %s: %v", full, err)
		}
	}
}

func runDoctor(t *testing.T, dir string) []Issue {
	t.Helper()
	issues, err := Run(Options{TargetDir: dir, Now: fixedNow()})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	return issues
}

func TestRun_RequiresTargetDir(t *testing.T) {
	_, err := Run(Options{})
	if err == nil {
		t.Fatalf("expected error for empty TargetDir")
	}
}

func TestRun_HealthyProjectHasNoErrors(t *testing.T) {
	tmp := t.TempDir()
	scaffoldHealthyProject(t, tmp)
	issues := runDoctor(t, tmp)
	if HasErrors(issues) {
		t.Errorf("healthy project should have no error-level issues, got:\n%+v", issues)
	}
}

func TestCheckFrontmatter_MissingKeyIsError(t *testing.T) {
	tmp := t.TempDir()
	scaffoldHealthyProject(t, tmp)
	// Rewrite SPEC.md without `version:`.
	bad := `---
project: sample
status: draft
updated: 2026-05-20
audience: [human, agent]
---

# Spec
`
	if err := os.WriteFile(filepath.Join(tmp, "SPEC.md"), []byte(bad), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	issues := runDoctor(t, tmp)
	found := false
	for _, iss := range issues {
		if iss.File == "SPEC.md" && iss.Level == LevelError && strings.Contains(iss.Message, "version") {
			found = true
		}
	}
	if !found {
		t.Errorf("expected an error about missing version in SPEC.md, got:\n%+v", issues)
	}
}

func TestCheckFrontmatter_SkipsSerenaLocalState(t *testing.T) {
	tmp := t.TempDir()
	scaffoldHealthyProject(t, tmp)
	serenaMemory := filepath.Join(tmp, ".serena", "memories", "core.md")
	if err := os.MkdirAll(filepath.Dir(serenaMemory), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(serenaMemory, []byte("# Local Serena memory\n"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	issues := runDoctor(t, tmp)
	for _, iss := range issues {
		if strings.HasPrefix(iss.File, ".serena/") {
			t.Fatalf("expected .serena files to be skipped, got issue: %+v", iss)
		}
	}
}

func TestCheckFrontmatter_SkipsNestedWorktrees(t *testing.T) {
	tmp := t.TempDir()
	scaffoldHealthyProject(t, tmp)

	claudeWT := filepath.Join(tmp, ".claude", "worktrees", "agent-1")
	if err := os.MkdirAll(claudeWT, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(claudeWT, ".git"), []byte("gitdir: /somewhere\n"), 0o644); err != nil {
		t.Fatalf("write .git: %v", err)
	}
	if err := os.WriteFile(filepath.Join(claudeWT, "AGENTS.md"), []byte("# worktree copy, no frontmatter\n"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	wt := filepath.Join(tmp, "scratch", "wt")
	if err := os.MkdirAll(wt, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(wt, ".git"), []byte("gitdir: /somewhere\n"), 0o644); err != nil {
		t.Fatalf("write .git: %v", err)
	}
	if err := os.WriteFile(filepath.Join(wt, "AGENTS.md"), []byte("# nested checkout, no frontmatter\n"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	skill := filepath.Join(tmp, ".claude", "skills", "local", "SKILL.md")
	if err := os.MkdirAll(filepath.Dir(skill), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(skill, []byte("# committed skill, no frontmatter\n"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	issues := runDoctor(t, tmp)
	sawSkill := false
	for _, iss := range issues {
		if strings.Contains(iss.File, ".claude/worktrees/") || strings.HasPrefix(iss.File, "scratch/wt/") {
			t.Fatalf("expected nested worktree files to be skipped, got issue: %+v", iss)
		}
		if iss.File == ".claude/skills/local/SKILL.md" {
			sawSkill = true
		}
	}
	if !sawSkill {
		t.Fatal("committed .claude skill must still be walked")
	}
}

func TestCheckLinks_BrokenLinkIsError(t *testing.T) {
	tmp := t.TempDir()
	scaffoldHealthyProject(t, tmp)
	// Remove docs/adr/0001-foo.md so AGENTS.md's link to it dangles.
	if err := os.Remove(filepath.Join(tmp, "docs", "adr", "0001-foo.md")); err != nil {
		t.Fatalf("remove: %v", err)
	}
	issues := runDoctor(t, tmp)
	found := false
	for _, iss := range issues {
		if iss.Level == LevelError && strings.Contains(iss.Message, "broken link") {
			found = true
		}
	}
	if !found {
		t.Errorf("expected broken-link error, got:\n%+v", issues)
	}
}

// brokenLinkIssues returns "file:line level" for each broken-link issue.
func brokenLinkIssues(t *testing.T, opts Options) []string {
	t.Helper()
	issues, err := checkLinks(opts)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, iss := range issues {
		got = append(got, fmt.Sprintf("%s:%d %s", iss.File, iss.Line, iss.Level))
	}
	return got
}

func TestCheckLinks_ManagedDocuments(t *testing.T) {
	tmp := t.TempDir()
	scaffoldHealthyProject(t, tmp)
	for rel, body := range map[string]string{
		"docs/adr/0002-bar.md": "[up](../../SPEC.md) [root](/SPEC.md)\n[gone](./0009-gone.md)\n",
		"docs/notes/own.md":    "[gone](gone.md)\n",
		"SPEC.md":              "[below a file](AGENTS.md/x)\n",
	} {
		path := filepath.Join(tmp, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	managed := Options{TargetDir: tmp, Includes: ManagedIncludeGlobs(tmp)}
	want := []string{"SPEC.md:1 warning", "docs/adr/0002-bar.md:2 warning"}
	if got := brokenLinkIssues(t, managed); !slices.Equal(got, want) {
		t.Errorf("managed documents = %q, want %q", got, want)
	}

	all := Options{TargetDir: tmp}
	want = append(want, "docs/notes/own.md:1 warning")
	if got := brokenLinkIssues(t, all); !slices.Equal(got, want) {
		t.Errorf("all documents = %q, want %q", got, want)
	}

	managed.Excludes = []string{"docs/adr/**"}
	want = []string{"SPEC.md:1 warning"}
	if got := brokenLinkIssues(t, managed); !slices.Equal(got, want) {
		t.Errorf("with docs/adr excluded = %q, want %q", got, want)
	}
}

func TestCheckADR_DeprecatedWithoutReplacementIsError(t *testing.T) {
	tmp := t.TempDir()
	scaffoldHealthyProject(t, tmp)
	bad := `---
project: sample
status: draft
version: 0.0.1
updated: 2026-05-20
audience: [human, agent]
---

# ADR 0001 — Foo

- **Status**: Deprecated
`
	if err := os.WriteFile(filepath.Join(tmp, "docs", "adr", "0001-foo.md"), []byte(bad), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	issues := runDoctor(t, tmp)
	found := false
	for _, iss := range issues {
		if iss.Level == LevelError && strings.Contains(iss.Message, "Deprecated ADR") {
			found = true
		}
	}
	if !found {
		t.Errorf("expected deprecated-ADR error, got:\n%+v", issues)
	}
}

func TestCheckMemory_TypeMismatchIsError(t *testing.T) {
	tmp := t.TempDir()
	scaffoldHealthyProject(t, tmp)
	memDir := filepath.Join(tmp, "docs", "memory")
	if err := os.MkdirAll(memDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	// Name says user.md but memory_type is "feedback" — mismatch.
	bad := `---
project: sample
status: draft
version: 0.0.1
updated: 2026-05-20
audience: [human, agent]
memory_type: feedback
---

# Memory — user
`
	if err := os.WriteFile(filepath.Join(memDir, "user.md"), []byte(bad), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	issues := runDoctor(t, tmp)
	found := false
	for _, iss := range issues {
		if iss.Level == LevelError && strings.Contains(iss.Message, "does not match filename") {
			found = true
		}
	}
	if !found {
		t.Errorf("expected memory_type mismatch error, got:\n%+v", issues)
	}
}

// TestCurrentTask covers ADR 0057. The working state has its own limits;
// an ordinary document of the same age and length stays quiet.
func TestCurrentTask(t *testing.T) {
	day := func(n int) string { return fixedNow().AddDate(0, 0, -n).Format("2006-01-02") }
	doc := func(updated string, lines int) string {
		head := "---\nproject: sample\nstatus: draft\nversion: 0.0.1\nupdated: " + updated + "\naudience: [human, agent]\n---\n"
		return head + strings.Repeat("line\n", lines-strings.Count(head, "\n"))
	}
	for name, tc := range map[string]struct {
		file, updated string
		lines         int
		want          []string
	}{
		"within both limits": {"docs/tasks/current.md", day(30), 200, nil},
		"stale":              {"docs/tasks/current.md", day(31), 200, []string{"updated.stale"}},
		"too long":           {"docs/tasks/current.md", day(30), 201, []string{"current-task.too-long"}},
		"another document":   {"docs/troubleshooting.md", day(31), 201, nil},
		"another task file":  {"docs/tasks/archive.md", day(31), 201, nil},
	} {
		t.Run(name, func(t *testing.T) {
			tmp := t.TempDir()
			writeMD(t, filepath.Join(tmp, filepath.FromSlash(tc.file)), doc(tc.updated, tc.lines))
			opts := Options{TargetDir: tmp, Now: fixedNow()}
			var got []string
			for _, check := range []Check{checkUpdated, checkCurrentTask} {
				issues, err := check(opts)
				if err != nil {
					t.Fatal(err)
				}
				for _, iss := range issues {
					if iss.Level != LevelWarning {
						t.Errorf("level = %v, want warning", iss.Level)
					}
					got = append(got, iss.Code)
				}
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("codes = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestCheckUpdated_StaleIsWarning(t *testing.T) {
	tmp := t.TempDir()
	scaffoldHealthyProject(t, tmp)
	// SPEC.md updated more than 365 days before fixedNow.
	stale := `---
project: sample
status: draft
version: 0.0.1
updated: 2024-01-01
audience: [human, agent]
---

# Spec
`
	if err := os.WriteFile(filepath.Join(tmp, "SPEC.md"), []byte(stale), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	issues := runDoctor(t, tmp)
	found := false
	for _, iss := range issues {
		if iss.File == "SPEC.md" && iss.Level == LevelWarning && strings.Contains(iss.Message, "365 days old") {
			found = true
		}
	}
	if !found {
		t.Errorf("expected stale-updated warning on SPEC.md, got:\n%+v", issues)
	}
}

func TestCheckEnvExample_UnreferencedIsWarning(t *testing.T) {
	tmp := t.TempDir()
	scaffoldHealthyProject(t, tmp)
	// Append a variable that AGENTS.md / ARCHITECTURE.md don't mention.
	env := "DATABASE_URL=postgres://localhost/sample\nUNUSED_TOKEN=secret\n"
	if err := os.WriteFile(filepath.Join(tmp, ".env.example"), []byte(env), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	issues := runDoctor(t, tmp)
	found := false
	for _, iss := range issues {
		if iss.File == ".env.example" && iss.Level == LevelWarning && strings.Contains(iss.Message, "UNUSED_TOKEN") {
			found = true
		}
	}
	if !found {
		t.Errorf("expected env unreferenced warning, got:\n%+v", issues)
	}
}

func TestCheckGlossary_SilentByDefault(t *testing.T) {
	tmp := t.TempDir()
	scaffoldHealthyProject(t, tmp)
	for _, iss := range runDoctor(t, tmp) {
		if iss.File == "GLOSSARY.md" {
			t.Errorf("glossary check must not report without Verbose, got: %+v", iss)
		}
	}
}

func TestCheckGlossary_UnusedTermIsInfoWhenVerbose(t *testing.T) {
	tmp := t.TempDir()
	scaffoldHealthyProject(t, tmp)
	issues, err := Run(Options{TargetDir: tmp, Now: fixedNow(), Verbose: true})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	found := false
	for _, iss := range issues {
		if iss.File == "GLOSSARY.md" && iss.Level == LevelInfo && strings.Contains(iss.Message, "orphan-term") {
			found = true
		}
	}
	if !found {
		t.Errorf("expected glossary unused-term info, got:\n%+v", issues)
	}
}

func TestCheckADRNumbering_DuplicateIsErrorGapIsInfo(t *testing.T) {
	tmp := t.TempDir()
	scaffoldHealthyProject(t, tmp)
	// Healthy scaffold already has 0001-foo.md. Add a duplicate of
	// number 0001 and a gap by jumping to 0003.
	adrBody := `---
project: sample
status: draft
version: 0.0.1
updated: 2026-05-20
audience: [human, agent]
---

# ADR

- **Status**: Accepted
`
	if err := os.WriteFile(filepath.Join(tmp, "docs", "adr", "0001-bar.md"), []byte(adrBody), 0o644); err != nil {
		t.Fatalf("write dup: %v", err)
	}
	if err := os.WriteFile(filepath.Join(tmp, "docs", "adr", "0003-baz.md"), []byte(adrBody), 0o644); err != nil {
		t.Fatalf("write gap: %v", err)
	}

	issues := runDoctor(t, tmp)

	dupFiles := map[string]bool{}
	var foundGap bool
	for _, iss := range issues {
		if strings.Contains(iss.Message, "duplicate ADR number 0001") {
			if iss.Level != LevelError {
				t.Errorf("duplicate ADR number must be an error, got %+v", iss)
			}
			dupFiles[iss.File] = true
		}
		if strings.Contains(iss.Message, "ADR number 0002 is unused") {
			if iss.Level != LevelInfo {
				t.Errorf("ADR number gap must stay info, got %+v", iss)
			}
			foundGap = true
		}
	}
	if !dupFiles["docs/adr/0001-foo.md"] || !dupFiles["docs/adr/0001-bar.md"] {
		t.Errorf("expected a duplicate-number error on both 0001 files, got:\n%+v", issues)
	}
	if !foundGap {
		t.Errorf("expected gap info issue for 0002, got:\n%+v", issues)
	}
}

func TestCheckADR_StatusSources(t *testing.T) {
	fm := func(status string) string {
		return "---\nproject: sample\nstatus: " + status + "\nversion: 0.0.1\nupdated: 2026-05-20\naudience: [human, agent]\n---\n\n# ADR\n"
	}
	cases := []struct {
		name, body string
		wantCode   string
		wantDepErr bool
	}{
		{
			name: "japanese status line with full-width colon",
			body: fm("draft") + "\n> **状態**：active\n",
		},
		{
			name:     "decision only in frontmatter",
			body:     fm("accepted"),
			wantCode: "adr.decision-in-frontmatter",
		},
		{
			name:     "frontmatter repeats the status line",
			body:     fm("accepted") + "\n- **Status**: Accepted\n",
			wantCode: "adr.decision-in-frontmatter",
		},
		{
			name:     "frontmatter disagrees with the status line",
			body:     fm("superseded") + "\n> **状態**: active\n",
			wantCode: "adr.status-conflict",
		},
		{
			name:       "deprecated status line needs a replacement",
			body:       fm("draft") + "\n- **Status**: Deprecated\n",
			wantDepErr: true,
		},
		{
			name:       "deprecated with only a date needs a replacement",
			body:       fm("draft") + "\n- **Status**: Deprecated (2026-12-02)\n",
			wantDepErr: true,
		},
		{
			name:       "japanese deprecated status line needs a replacement",
			body:       fm("draft") + "\n- **状態**: deprecated\n",
			wantDepErr: true,
		},
		{
			name: "deprecated with a reason needs no replacement",
			body: fm("draft") + "\n- **Status**: Deprecated (2026-12-02) — the feature was removed\n",
		},
		{
			name: "japanese deprecated status line with a reason",
			body: fm("draft") + "\n- **状態**：deprecated（対象の機能を撤去した）\n",
		},
		{
			name:     "deprecated only in frontmatter is not read as the decision",
			body:     fm("deprecated"),
			wantCode: "adr.decision-in-frontmatter",
		},
		{
			name:     "lifecycle frontmatter and no status line",
			body:     fm("draft"),
			wantCode: "adr.missing-status",
		},
		{
			name:     "no status anywhere",
			body:     "# ADR\n\nNo metadata.\n",
			wantCode: "adr.missing-status",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tmp := t.TempDir()
			scaffoldHealthyProject(t, tmp)
			if err := os.WriteFile(filepath.Join(tmp, "docs", "adr", "0002-case.md"), []byte(tc.body), 0o644); err != nil {
				t.Fatalf("write: %v", err)
			}
			var gotCodes []string
			var gotDep bool
			for _, iss := range runDoctor(t, tmp) {
				if iss.File != "docs/adr/0002-case.md" {
					continue
				}
				if strings.HasPrefix(iss.Code, "adr.") {
					gotCodes = append(gotCodes, iss.Code)
				}
				if strings.Contains(iss.Message, "Deprecated ADR") {
					gotDep = true
				}
			}
			var want []string
			if tc.wantCode != "" {
				want = []string{tc.wantCode}
			}
			if strings.Join(gotCodes, ",") != strings.Join(want, ",") {
				t.Errorf("adr codes = %v, want %v", gotCodes, want)
			}
			if gotDep != tc.wantDepErr {
				t.Errorf("deprecated error reported = %v, want %v", gotDep, tc.wantDepErr)
			}
		})
	}
}

func TestExcludes_SuppressFrontmatterUpdatedAndGlossary(t *testing.T) {
	tmp := t.TempDir()
	scaffoldHealthyProject(t, tmp)

	// A SKILL.md without aikata frontmatter (Claude Code plugin
	// layout). Without exclusion this triggers
	// `frontmatter.missing` errors. It also contains an obvious
	// `orphan-term` reference; if the glossary check still sees
	// it, the existing TestCheckGlossary_UnusedTermIsInfo would
	// no longer find the info issue.
	pluginDir := filepath.Join(tmp, "plugins", "job-search", "skills", "mock")
	if err := os.MkdirAll(pluginDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	skillBody := `---
name: mock-interview
description: Use when the user practices interviews.
---

# Mock interview

orphan-term is mentioned here.
`
	if err := os.WriteFile(filepath.Join(pluginDir, "SKILL.md"), []byte(skillBody), 0o644); err != nil {
		t.Fatalf("write SKILL.md: %v", err)
	}
	// A stale-dated file under plugins/ would trip checkUpdated
	// without exclusion.
	staleBody := `---
name: legacy
description: legacy reference.
updated: 2024-01-01
---

# legacy
`
	if err := os.WriteFile(filepath.Join(pluginDir, "references.md"), []byte(staleBody), 0o644); err != nil {
		t.Fatalf("write references.md: %v", err)
	}

	// Sanity: without exclude, the SKILL.md error is reported.
	t.Run("without exclude reports errors", func(t *testing.T) {
		issues, err := Run(Options{TargetDir: tmp, Now: fixedNow()})
		if err != nil {
			t.Fatalf("Run: %v", err)
		}
		var sawFrontmatter bool
		for _, iss := range issues {
			if strings.HasPrefix(iss.File, "plugins/") && iss.Level == LevelError {
				sawFrontmatter = true
			}
		}
		if !sawFrontmatter {
			t.Errorf("expected at least one error under plugins/ without exclude, got:\n%+v", issues)
		}
	})

	// With exclude, no plugins/ issue should remain at any level,
	// and the glossary check's orphan-term info should still fire
	// (the SKILL.md mention is excluded from the corpus).
	t.Run("with exclude suppresses all checks", func(t *testing.T) {
		issues, err := Run(Options{
			TargetDir: tmp,
			Now:       fixedNow(),
			Excludes:  []string{"plugins/**"},
			Verbose:   true,
		})
		if err != nil {
			t.Fatalf("Run: %v", err)
		}
		var sawGlossaryOrphan bool
		for _, iss := range issues {
			if strings.HasPrefix(iss.File, "plugins/") {
				t.Errorf("excluded path still reported: %+v", iss)
			}
			if iss.File == "GLOSSARY.md" && iss.Level == LevelInfo && strings.Contains(iss.Message, "orphan-term") {
				sawGlossaryOrphan = true
			}
		}
		if !sawGlossaryOrphan {
			t.Errorf("excluded corpus should not satisfy glossary reference; expected orphan-term info to still fire, got:\n%+v", issues)
		}
	})
}

func TestFormat_RendersAllLevels(t *testing.T) {
	issues := []Issue{
		{Level: LevelError, File: "a.md", Line: 5, Message: "boom"},
		{Level: LevelWarning, File: "b.md", Message: "hmm"},
		{Level: LevelInfo, File: "c.md", Line: 1, Message: "fyi"},
	}
	var buf bytes.Buffer
	if err := Format(&buf, issues); err != nil {
		t.Fatalf("Format: %v", err)
	}
	want := []string{"a.md:5: [error] boom", "b.md: [warning] hmm", "c.md:1: [info] fyi"}
	for _, w := range want {
		if !strings.Contains(buf.String(), w) {
			t.Errorf("Format output missing %q:\n%s", w, buf.String())
		}
	}
}

func TestHasErrors(t *testing.T) {
	if HasErrors(nil) {
		t.Error("HasErrors(nil) should be false")
	}
	warnings := []Issue{{Level: LevelWarning, File: "x"}}
	if HasErrors(warnings) {
		t.Error("HasErrors on warnings-only should be false")
	}
	mixed := []Issue{{Level: LevelWarning, File: "x"}, {Level: LevelError, File: "y"}}
	if !HasErrors(mixed) {
		t.Error("HasErrors on mixed should be true")
	}
}

func TestCheckUpdated_InvalidDate(t *testing.T) {
	dir := t.TempDir()
	writeMD(t, filepath.Join(dir, "SPEC.md"), "---\nupdated: 2026-02-30\n---\n# SPEC\n")
	issues, err := checkUpdated(Options{TargetDir: dir, Now: fixedDate()})
	if err != nil || len(issues) != 1 || issues[0].Code != "updated.invalid" || issues[0].Level != LevelError {
		t.Fatalf("expected invalid date diagnostic, got %+v, %v", issues, err)
	}
}
