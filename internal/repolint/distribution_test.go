package repolint

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/shigindo-inc/aikata/internal/docmeta"
)

// firstPartySkills is the capability-named skill surface (ADR 0043) shipped
// from the single aikata plugin: the CLI-wrapper responsibility
// (manage-docs), the in-repo context-maintenance loop (track-context), the
// downstream doc-refresh loop (refresh-docs), the structure-migration
// assistant (migrate-structure, ADR 0046), the per-feature design loop
// (model-feature), the ADR inventory (adr-inventory, ADR 0052), and the
// working-state tidy (tidy-working-state, ADR 0062).
var firstPartySkills = []string{"manage-docs", "track-context", "refresh-docs", "migrate-structure", "model-feature", "adr-inventory", "tidy-working-state"}

// TestSkillCopiesMatchCanonical enforces the copy boundary of ADR 0040 /
// ADR 0041: `dist/universal-skill/<skill>/SKILL.md` is the single
// canonical source for each skill's content, and every per-platform copy
// is byte-identical to it. Copies exist only for per-platform discovery
// location, never for content. Every platform now uses the
// `<base>/<skill>/SKILL.md` directory layout (ADR 0041); the Codex copy
// additionally carries a byte-identical `agents/openai.yaml`, which the
// other platforms ignore.
func TestSkillCopiesMatchCanonical(t *testing.T) {
	root := repoRoot(t)

	for _, skill := range firstPartySkills {
		canonicalSkill := "dist/universal-skill/" + skill + "/SKILL.md"
		skillCopies := []string{
			"dist/codex/plugin/skills/" + skill + "/SKILL.md",
			"dist/claude-code/plugin/skills/" + skill + "/SKILL.md",
			"dist/claude-code/skill/" + skill + "/SKILL.md",
		}
		for _, copyPath := range skillCopies {
			assertFilesEqual(t, root, canonicalSkill, copyPath)
		}

		assertFilesEqual(t, root,
			"dist/universal-skill/"+skill+"/agents/openai.yaml",
			"dist/codex/plugin/skills/"+skill+"/agents/openai.yaml",
		)
	}
}

// TestSkillLinksStayInsideTheSkill keeps skills readable after install:
// only the skill's own directory is copied, so a relative link to a file of
// this repository leads nowhere.
func TestSkillLinksStayInsideTheSkill(t *testing.T) {
	root := repoRoot(t)

	for _, skill := range firstPartySkills {
		dir := filepath.Join(root, "dist", "universal-skill", skill)
		body, err := os.ReadFile(filepath.Join(dir, "SKILL.md"))
		if err != nil {
			t.Fatal(err)
		}
		for _, link := range docmeta.ExtractLinks(body) {
			target := filepath.FromSlash(link.Target)
			if !filepath.IsLocal(target) {
				t.Errorf("%s/SKILL.md:%d: %s leaves the skill's directory", skill, link.Line, link.Raw)
				continue
			}
			if _, err := os.Stat(filepath.Join(dir, target)); err != nil {
				t.Errorf("%s/SKILL.md:%d: %s: %v", skill, link.Line, link.Raw, err)
			}
		}
	}
}

// TestClaudePluginSkillsAreAutoDiscoverable guards the Claude Code plugin
// skill layout (ADR 0041). Claude Code auto-discovers plugin skills as
// `skills/<name>/SKILL.md` directories; flat `skills/<name>.md` files
// (the v0.10.0–v0.10.2 shape) silently fail to load. Each first-party
// skill must exist in directory form, and no flat skill `.md` files may
// remain.
func TestClaudePluginSkillsAreAutoDiscoverable(t *testing.T) {
	root := repoRoot(t)
	skillsDir := filepath.Join(root, "dist", "claude-code", "plugin", "skills")

	for _, skill := range firstPartySkills {
		mustExistFile(t, filepath.Join(skillsDir, skill, "SKILL.md"))
	}

	entries, err := os.ReadDir(skillsDir)
	if err != nil {
		t.Fatalf("read %s: %v", skillsDir, err)
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".") {
			continue // ignore OS/editor cruft like .DS_Store
		}
		if !e.IsDir() {
			t.Errorf("dist/claude-code/plugin/skills/%s is a flat file; plugin skills must be <name>/SKILL.md directories (ADR 0041)", e.Name())
		}
	}
}

// userInvocableSkills are the skills a user starts by name, as
// `/aikata:<name>` in the Claude Code plugin. The others only fire when
// their description matches the work at hand (ADR 0055).
var userInvocableSkills = []string{"manage-docs", "refresh-docs", "migrate-structure"}

func TestSkillUserInvocable(t *testing.T) {
	root := repoRoot(t)
	for _, skill := range firstPartySkills {
		path := "dist/universal-skill/" + skill + "/SKILL.md"
		body, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(path)))
		if err != nil {
			t.Fatal(err)
		}
		parts := strings.SplitN(string(body), "---\n", 3)
		if len(parts) != 3 {
			t.Fatalf("%s has no frontmatter", path)
		}
		var fm struct {
			UserInvocable *bool `yaml:"user-invocable"`
		}
		if err := yaml.Unmarshal([]byte(parts[1]), &fm); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		got := fm.UserInvocable == nil || *fm.UserInvocable
		if want := slices.Contains(userInvocableSkills, skill); got != want {
			t.Errorf("%s: user-invocable = %v, want %v (ADR 0055)", path, got, want)
		}
	}
}

// TestClaudePluginCommandsDoNotShadowSkills: Claude Code resolves
// `aikata:<name>` to the command when a command and a skill share a name,
// even for a Skill tool call, so the skill's instructions never load
// (ADR 0055).
func TestClaudePluginCommandsDoNotShadowSkills(t *testing.T) {
	pluginDir := filepath.Join(repoRoot(t), "dist", "claude-code", "plugin")
	for _, skill := range firstPartySkills {
		if _, err := os.Stat(filepath.Join(pluginDir, "commands", skill+".md")); err == nil {
			t.Errorf("dist/claude-code/plugin/commands/%s.md hides the skill of the same name (ADR 0055)", skill)
		}
	}
}

func TestClaudePluginManifestIsMetadataOnly(t *testing.T) {
	var manifest map[string]any
	readJSON(t, filepath.Join(repoRoot(t), "dist", "claude-code", "plugin", ".claude-plugin", "plugin.json"), &manifest)
	for _, key := range []string{"commands", "components"} {
		if _, ok := manifest[key]; ok {
			t.Errorf("Claude plugin manifest declares `%s`; use auto-discovery (ADR 0041)", key)
		}
	}
}

func mustExistFile(t *testing.T, path string) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Errorf("expected file %s: %v", path, err)
		return
	}
	if info.IsDir() {
		t.Errorf("expected %s to be a file, got directory", path)
	}
}

func TestCodexMarketplacePointsAtTrackedPlugin(t *testing.T) {
	root := repoRoot(t)

	var marketplace struct {
		Plugins []struct {
			Name   string `json:"name"`
			Source struct {
				Source string `json:"source"`
				Path   string `json:"path"`
			} `json:"source"`
		} `json:"plugins"`
	}
	readJSON(t, filepath.Join(root, ".agents", "plugins", "marketplace.json"), &marketplace)

	if len(marketplace.Plugins) != 1 {
		t.Fatalf("Codex marketplace plugins = %d, want 1", len(marketplace.Plugins))
	}
	plugin := marketplace.Plugins[0]
	if plugin.Name != "aikata" {
		t.Fatalf("Codex marketplace plugin name = %q, want %q", plugin.Name, "aikata")
	}
	if plugin.Source.Source != "local" {
		t.Fatalf("Codex marketplace source = %q, want %q", plugin.Source.Source, "local")
	}
	if plugin.Source.Path != "./dist/codex/plugin" {
		t.Fatalf("Codex marketplace path = %q, want %q", plugin.Source.Path, "./dist/codex/plugin")
	}

	info, err := os.Stat(filepath.Join(root, filepath.FromSlash(plugin.Source.Path)))
	if err != nil {
		t.Fatalf("stat Codex marketplace plugin directory: %v", err)
	}
	if !info.IsDir() {
		t.Fatalf("Codex marketplace plugin path is not a directory: %s", plugin.Source.Path)
	}
}

func TestPluginVersionsStayInLockstep(t *testing.T) {
	root := repoRoot(t)

	var claudeMarketplace struct {
		Version string `json:"version"`
		Plugins []struct {
			Version string `json:"version"`
		} `json:"plugins"`
	}
	readJSON(t, filepath.Join(root, ".claude-plugin", "marketplace.json"), &claudeMarketplace)
	if len(claudeMarketplace.Plugins) != 1 {
		t.Fatalf("Claude marketplace plugins = %d, want 1", len(claudeMarketplace.Plugins))
	}

	var claudePlugin struct {
		Version string `json:"version"`
	}
	readJSON(t, filepath.Join(root, "dist", "claude-code", "plugin", ".claude-plugin", "plugin.json"), &claudePlugin)

	var codexPlugin struct {
		Version string `json:"version"`
	}
	readJSON(t, filepath.Join(root, "dist", "codex", "plugin", ".codex-plugin", "plugin.json"), &codexPlugin)

	want := claudeMarketplace.Version
	versions := map[string]string{
		".claude-plugin/marketplace.json plugins[0]":         claudeMarketplace.Plugins[0].Version,
		"dist/claude-code/plugin/.claude-plugin/plugin.json": claudePlugin.Version,
		"dist/codex/plugin/.codex-plugin/plugin.json":        codexPlugin.Version,
	}
	for path, got := range versions {
		if got != want {
			t.Errorf("%s version = %q, want lockstep version %q", path, got, want)
		}
	}
}

// TestSkillFrontmatterParsesAsYAML guards against malformed SKILL.md
// frontmatter shipping undetected. `aikata doctor` excludes dist/, so a
// description containing a YAML-breaking sequence (e.g. an unquoted
// `: ` colon-space, which the agent skill ecosystem and Claude Code /
// Codex parse as a mapping) would otherwise pass every existing check
// while leaving the skill unloadable on every platform. Each first-party
// skill file's frontmatter must parse as a YAML mapping with a non-empty
// name and description.
func TestSkillFrontmatterParsesAsYAML(t *testing.T) {
	root := repoRoot(t)

	var skillFiles []string
	for _, skill := range firstPartySkills {
		skillFiles = append(skillFiles,
			"dist/universal-skill/"+skill+"/SKILL.md",
			"dist/codex/plugin/skills/"+skill+"/SKILL.md",
			"dist/claude-code/plugin/skills/"+skill+"/SKILL.md",
			"dist/claude-code/skill/"+skill+"/SKILL.md",
		)
	}

	for _, rel := range skillFiles {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatalf("read %s: %v", rel, err)
		}
		fm, ok := frontmatterBytes(data)
		if !ok {
			t.Errorf("%s: missing `---` frontmatter block", rel)
			continue
		}
		var meta struct {
			Name        string `yaml:"name"`
			Description string `yaml:"description"`
		}
		if err := yaml.Unmarshal(fm, &meta); err != nil {
			t.Errorf("%s: frontmatter is not valid YAML: %v", rel, err)
			continue
		}
		if meta.Name == "" {
			t.Errorf("%s: frontmatter `name` is empty", rel)
		}
		if meta.Description == "" {
			t.Errorf("%s: frontmatter `description` is empty (likely a YAML parse truncation)", rel)
		}
	}
}

// frontmatterBytes returns the bytes between the first two `---` fence
// lines of a Markdown file, and whether such a block was found.
func frontmatterBytes(data []byte) ([]byte, bool) {
	lines := bytes.Split(data, []byte("\n"))
	if len(lines) == 0 || string(bytes.TrimRight(lines[0], "\r")) != "---" {
		return nil, false
	}
	var body [][]byte
	for _, line := range lines[1:] {
		if string(bytes.TrimRight(line, "\r")) == "---" {
			return bytes.Join(body, []byte("\n")), true
		}
		body = append(body, line)
	}
	return nil, false
}

func assertFilesEqual(t *testing.T, root, wantPath, gotPath string) {
	t.Helper()
	want, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(wantPath)))
	if err != nil {
		t.Fatalf("read %s: %v", wantPath, err)
	}
	got, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(gotPath)))
	if err != nil {
		t.Fatalf("read %s: %v", gotPath, err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("%s must be byte-identical to %s", gotPath, wantPath)
	}
}

func readJSON(t *testing.T, path string, value any) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	if err := json.Unmarshal(data, value); err != nil {
		t.Fatalf("decode %s: %v", path, err)
	}
}
