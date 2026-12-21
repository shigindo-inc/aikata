package scaffold

import (
	"reflect"
	"testing"

	"github.com/shigindo-inc/aikata/internal/config"
)

func TestOptionsFromConfig(t *testing.T) {
	got := OptionsFromConfig(config.AikataYaml{
		Project:   config.Project{Name: "demo", Lang: "ja"},
		Stacks:    []string{"flutter"},
		Workflows: []string{config.GitWorkflow},
		Git:       config.Git{Mode: config.GitModeDirect},
		AITools:   []string{"claude"},
	})
	want := Options{
		ProjectName: "demo",
		Lang:        "ja",
		Stacks:      []string{"flutter"},
		Workflows:   []string{config.GitWorkflow},
		GitMode:     config.GitModeDirect,
		AITools:     []string{"claude"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("OptionsFromConfig = %+v, want %+v", got, want)
	}
}

// TestOptionsFromConfig_EveryComponent fails when a field is added to
// config.Components without being mapped.
func TestOptionsFromConfig_EveryComponent(t *testing.T) {
	typ := reflect.TypeOf(config.Components{})
	for i := 0; i < typ.NumField(); i++ {
		name := typ.Field(i).Name
		t.Run(name, func(t *testing.T) {
			var cfg config.AikataYaml
			reflect.ValueOf(&cfg.Components).Elem().Field(i).SetBool(true)
			opt := reflect.ValueOf(OptionsFromConfig(cfg)).FieldByName("With" + name)
			if !opt.IsValid() || !opt.Bool() {
				t.Errorf("components.%s does not set Options.With%s", name, name)
			}
		})
	}
}

func TestOptionsFromConfig_LegacyFeatures(t *testing.T) {
	got := OptionsFromConfig(config.AikataYaml{
		Features: map[string]bool{"tdd": true, "monorepo": true, "obsidian_hints": true},
	})
	if want := (Options{WithTDD: true, WithMonorepo: true}); !reflect.DeepEqual(got, want) {
		t.Errorf("OptionsFromConfig = %+v, want %+v", got, want)
	}
}
