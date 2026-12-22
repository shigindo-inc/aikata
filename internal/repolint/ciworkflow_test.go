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
		Strategy struct {
			Matrix struct {
				Go []string `yaml:"go"`
			} `yaml:"matrix"`
		} `yaml:"strategy"`
		Needs []string          `yaml:"needs"`
		Env   map[string]string `yaml:"env"`
		Steps []struct {
			Name string            `yaml:"name"`
			Env  map[string]string `yaml:"env"`
			With map[string]string `yaml:"with"`
			Run  string            `yaml:"run"`
		} `yaml:"steps"`
	} `yaml:"jobs"`
}

func loadCI(t *testing.T) workflow {
	t.Helper()
	return loadWorkflow(t, "ci.yml")
}

func loadWorkflow(t *testing.T, name string) workflow {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), ".github", "workflows", name))
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	var wf workflow
	if err := yaml.Unmarshal(raw, &wf); err != nil {
		t.Fatalf("parse %s: %v", name, err)
	}
	return wf
}

// TestGoVersionIsTheSameEverywhere: the minimum in go.mod must be the version
// that CI tests, that releases are built with, and that govulncheck scans.
func TestGoVersionIsTheSameEverywhere(t *testing.T) {
	mod, err := os.ReadFile(filepath.Join(repoRoot(t), "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?m)^go (\d+\.\d+)`).FindStringSubmatch(string(mod))
	if m == nil {
		t.Fatal("go.mod has no go directive")
	}
	want := m[1]

	if got := loadCI(t).Jobs["test"].Strategy.Matrix.Go; len(got) != 1 || got[0] != want {
		t.Errorf("ci.yml tests Go %v, go.mod says %s", got, want)
	}
	for file, job := range map[string]string{"release.yml": "goreleaser", "govulncheck.yml": "govulncheck"} {
		found := false
		for _, step := range loadWorkflow(t, file).Jobs[job].Steps {
			if v, ok := step.With["go-version"]; ok {
				found = true
				if v != want {
					t.Errorf("%s uses Go %s, go.mod says %s", file, v, want)
				}
			}
		}
		if !found {
			t.Errorf("%s: job %s sets no go-version", file, job)
		}
	}
}

// TestReleaseTestsBeforePublishing: a tag can point at a commit whose CI run
// failed or never ran, so the release job must test it itself.
func TestReleaseTestsBeforePublishing(t *testing.T) {
	tested := false
	for _, step := range loadWorkflow(t, "release.yml").Jobs["goreleaser"].Steps {
		if strings.Contains(step.Run, "go test") {
			tested = true
		}
		if strings.HasPrefix(step.With["args"], "release") {
			if !tested {
				t.Error("release.yml publishes before it runs the tests")
			}
			return
		}
	}
	t.Error("release.yml has no goreleaser release step")
}

var changelogVersion = regexp.MustCompile(`(?m)^## \[(\d+\.\d+\.\d+)\]`)

// oldestAllowedPin is the second newest version in CHANGELOG.md. The
// release-preparation PR writes the newest heading before its own tag exists,
// so only the one below it is sure to be installable.
func oldestAllowedPin(changelog string) (string, bool) {
	m := changelogVersion.FindAllStringSubmatch(changelog, 2)
	if len(m) < 2 {
		return "", false
	}
	return m[1][1], true
}

func TestOldestAllowedPin(t *testing.T) {
	released := "## [Unreleased]\n\n## [0.18.0] - 2026-12-21\n\n## [0.17.0] - 2026-11-27\n"
	preparing := strings.Replace(released, "## [0.18.0]", "## [0.19.0] - 2027-01-10\n\n## [0.18.0]", 1)
	for name, tc := range map[string]struct{ changelog, want string }{
		"after a release":              {released, "0.17.0"},
		"while preparing the next one": {preparing, "0.18.0"},
	} {
		if got, ok := oldestAllowedPin(tc.changelog); !ok || got != tc.want {
			t.Errorf("%s: got %q, %v; want %q", name, got, ok, tc.want)
		}
	}
	if got, ok := oldestAllowedPin("## [Unreleased]\n\n## [0.1.0] - 2026-05-01\n"); ok {
		t.Errorf("single release: got %q, want none", got)
	}
}

// TestInstallSmokePinIsCurrent keeps the install-script smoke test honest.
// scripts/install.sh is only exercised against whatever release the pin names,
// so a stale pin quietly stops covering the current install path: the job stays
// green while the script is never run against a recent release. The comment on
// the job asks a human to bump the pin; this check makes CI fail when it is
// more than one release behind, with a message naming the version to pin.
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

	changelog, err := os.ReadFile(filepath.Join(repoRoot(t), "CHANGELOG.md"))
	if err != nil {
		t.Fatalf("read CHANGELOG.md: %v", err)
	}
	oldest, ok := oldestAllowedPin(string(changelog))
	if !ok {
		t.Fatal("CHANGELOG.md has fewer than two `## [X.Y.Z]` headings")
	}

	pinned, err := release.ParseSemVer(pin)
	if err != nil {
		t.Fatalf("install-script pins AIKATA_VERSION: %q, which is not a release version: %v", pin, err)
	}
	allowed, err := release.ParseSemVer(oldest)
	if err != nil {
		t.Fatalf("CHANGELOG.md release %q is not a release version: %v", oldest, err)
	}

	if pinned.Compare(allowed) < 0 {
		t.Errorf("install-script pins AIKATA_VERSION: %s, more than one release behind CHANGELOG.md; set AIKATA_VERSION: v%s so scripts/install.sh is exercised against a current release",
			pin, oldest)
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

	reads, asserts := false, false
	for _, step := range gate.Steps {
		if strings.Contains(step.Env["GORELEASER_RESULT"], "goreleaser-check") {
			reads = true
			asserts = strings.Contains(step.Run, `test "$GORELEASER_RESULT" = success`)
		}
	}
	if !reads {
		t.Error("ci-gate does not read needs.goreleaser-check.result; adding the need alone does not make the job's failure block the gate")
	} else if !asserts {
		t.Error("ci-gate reads needs.goreleaser-check.result but does not test that it is success")
	}
}
