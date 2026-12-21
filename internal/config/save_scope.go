package config

import (
	"errors"
	"fmt"
	"os"
	"slices"

	"github.com/shigindo-inc/aikata/internal/atomicfile"

	"gopkg.in/yaml.v3"
)

// SaveScope writes the language, stacks, and monorepo settings of cfg to
// the aikata.yaml of root, and leaves every other key and comment alone.
// Save would drop the comments. The file is not touched when these settings
// already match.
func SaveScope(root string, cfg AikataYaml) error {
	path, err := Resolve(root)
	if err != nil {
		return err
	}
	body, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("config: read aikata.yaml: %w", err)
	}
	saved, err := Unmarshal(body)
	if err != nil {
		return err
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(body, &doc); err != nil {
		return fmt.Errorf("config: parse aikata.yaml: %w", err)
	}
	node := documentRoot(&doc)
	if node == nil {
		return errors.New("config: aikata.yaml is not a mapping")
	}

	changed := false
	set := func(parent *yaml.Node, key string, value any) error {
		var v yaml.Node
		if err := v.Encode(value); err != nil {
			return fmt.Errorf("config: encode %s: %w", key, err)
		}
		if old := findMapValue(parent, key); old != nil {
			v.HeadComment, v.LineComment, v.FootComment = old.HeadComment, old.LineComment, old.FootComment
		}
		setMapKey(parent, key, &v)
		changed = true
		return nil
	}
	child := func(key string) *yaml.Node {
		if n := findMapValue(node, key); n != nil && n.Kind == yaml.MappingNode {
			return n
		}
		n := &yaml.Node{Kind: yaml.MappingNode}
		setMapKey(node, key, n)
		return n
	}

	if saved.Project.Lang != cfg.Project.Lang {
		if err := set(child("project"), "lang", cfg.Project.Lang); err != nil {
			return err
		}
	}
	if !slices.Equal(saved.Stacks, cfg.Stacks) {
		if err := set(node, "stacks", cfg.Stacks); err != nil {
			return err
		}
	}
	if saved.Components.Monorepo != cfg.Components.Monorepo {
		if err := set(child("components"), "monorepo", cfg.Components.Monorepo); err != nil {
			return err
		}
	}
	// The pre-v2 key still turns the component on, so an off switch has to
	// remove it (ADR 0016).
	if saved.Features["monorepo"] && !cfg.Features["monorepo"] {
		removeMapKey(findMapValue(node, "features"), "monorepo")
		changed = true
	}
	if !changed {
		return nil
	}
	out, err := yaml.Marshal(&doc)
	if err != nil {
		return fmt.Errorf("config: marshal aikata.yaml: %w", err)
	}
	if err := atomicfile.Write(root, path, out, 0o644); err != nil {
		return fmt.Errorf("config: write aikata.yaml: %w", err)
	}
	return nil
}
