package config

import (
	"os"
	"strings"
	"testing"
)

func TestSaveScope_KeepsCommentsAndOtherKeys(t *testing.T) {
	root := t.TempDir()
	const before = `version: 2
project:
    name: demo
    lang: en # team language
components:
    memory: true
    monorepo: false
features:
    monorepo: true
sync:
    # we rewrote this one
    own:
        - README.md
future_key: kept
`
	if err := Save(root, Default("demo", "en")); err != nil {
		t.Fatal(err)
	}
	path := PrimaryPath(root)
	if err := os.WriteFile(path, []byte(before), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := SaveScope(root, cfg); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(path); string(got) != before {
		t.Errorf("saving equal settings changed the file:\n%s", got)
	}

	cfg.Project.Lang = "ja"
	cfg.Stacks = []string{"flutter"}
	delete(cfg.Features, "monorepo")
	if err := SaveScope(root, cfg); err != nil {
		t.Fatal(err)
	}
	want := strings.NewReplacer(
		"lang: en #", "lang: ja #",
		"features:\n    monorepo: true\n", "features: {}\n",
	).Replace(before) + "stacks:\n    - flutter\n"
	if got, _ := os.ReadFile(path); string(got) != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}
