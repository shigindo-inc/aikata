package repolint

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/shigindo-inc/aikata/internal/release"
)

// workflow is the subset of the GitHub Actions schema the two CI gates below
// need: each job's `needs`, its job-level `env`, and its steps.
type workflow struct {
	Jobs map[string]struct {
		Needs []string          `yaml:"needs"`
		Env   map[string]string `yaml:"env"`
		Steps []struct {
			Name string            `yaml:"name"`
			Env  map[string]string `yaml:"env"`
			Run  string            `yaml:"run"`
		} `yaml:"steps"`
	} `yaml:"jobs"`
}

// loadCI parses .github/workflows/ci.yml.
func loadCI(t *testing.T) workflow {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatalf("read ci.yml: %v", err)
	}
	var wf workflow
	if err := yaml.Unmarshal(raw, &wf); err != nil {
		t.Fatalf("parse ci.yml: %v", err)
	}
	return wf
}

var changelogVersion = regexp.MustCompile(`(?m)^## \[(\d+\.\d+\.\d+)\]`)

// newestChangelogVersion is the highest released version recorded in
// CHANGELOG.md. The release-preparation PR writes this heading before its own
// tag exists, so it is the latest existing release without a network call.
func newestChangelogVersion(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), "CHANGELOG.md"))
	if err != nil {
		t.Fatalf("read CHANGELOG.md: %v", err)
	}
	m := changelogVersion.FindStringSubmatch(string(raw))
	if m == nil {
		t.Fatal("CHANGELOG.md has no released `## [X.Y.Z]` heading")
	}
	return m[1]
}

// TestInstallSmokePinIsCurrent keeps the install-script smoke test honest.
// scripts/install.sh is only exercised against whatever release the pin names,
// so a stale pin quietly stops covering the current install path: the job stays
// green while the script is never run against a recent release. The comment on
// the job asks a human to bump the pin on every tag; this check makes CI fail
// when that is forgotten, with a message naming the expected version.
func TestInstallSmokePinIsCurrent(t *testing.T) {
	wf := loadCI(t)

	job, ok := wf.Jobs["install-script"]
	if !ok {
		t.Fatal("ci.yml has no install-script job; the install smoke test disappeared")
	}

	pin := strings.TrimSpace(job.Env["AIKATA_VERSION"])
	if pin == "" {
		t.Fatal("install-script no longer sets AIKATA_VERSION; the smoke test would query the release API unpinned")
	}

	newest := newestChangelogVersion(t)

	pinned, err := release.ParseSemVer(pin)
	if err != nil {
		t.Fatalf("install-script pins AIKATA_VERSION: %q, which is not a release version: %v", pin, err)
	}
	latest, err := release.ParseSemVer(newest)
	if err != nil {
		t.Fatalf("CHANGELOG.md newest release %q is not a release version: %v", newest, err)
	}

	if pinned.Compare(latest) < 0 {
		t.Errorf("install-script pins AIKATA_VERSION: %s, but the newest released version is %s; set AIKATA_VERSION: v%s so scripts/install.sh is exercised against a current release",
			pin, newest, newest)
	}
}

// TestCIGateRequiresGoreleaserCheck keeps `goreleaser-check` inside the one
// check branch protection requires. A job that no gate needs can fail without
// blocking a merge, so a broken .goreleaser.yml would only surface at release
// time — exactly what the job exists to prevent.
func TestCIGateRequiresGoreleaserCheck(t *testing.T) {
	wf := loadCI(t)

	gate, ok := wf.Jobs["ci-gate"]
	if !ok {
		t.Fatal("ci.yml has no ci-gate job; branch protection requires its check name")
	}

	if _, ok := wf.Jobs["goreleaser-check"]; !ok {
		t.Fatal("ci.yml has no goreleaser-check job")
	}

	required := false
	for _, need := range gate.Needs {
		if need == "goreleaser-check" {
			required = true
			break
		}
	}
	if !required {
		t.Errorf("ci-gate needs %v but not goreleaser-check; a broken .goreleaser.yml would not fail `ci gate`", gate.Needs)
	}

	verifies := false
	for _, step := range gate.Steps {
		for key, val := range step.Env {
			if key == "GORELEASER_RESULT" && strings.Contains(val, "goreleaser-check") {
				verifies = true
			}
		}
		if strings.Contains(step.Run, "GORELEASER_RESULT") && strings.Contains(step.Run, "goreleaser-check") {
			verifies = true
		}
	}
	if !verifies {
		t.Error("ci-gate does not read needs.goreleaser-check.result; adding the need alone does not make the job's failure block the gate")
	}
}
