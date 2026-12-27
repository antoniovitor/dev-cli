package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestCustomKits(t *testing.T) {

	config := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", config)
	paths, err := sharedKits()
	if err != nil {
		t.Fatal(err)
	}
	customCodex, customOpenCode := paths.codex, paths.openCode
	kits := []string{customCodex, customOpenCode, "sbx/github-cli:latest"}
	if err := paths.validate("shell", kits); err != nil {
		t.Fatal(err)
	}
	if err := prepareCustomKits(kits); err != nil {
		t.Fatal(err)
	}
	var owners []string
	for ref, flag := range map[string]string{customCodex: "--dangerously-bypass-approvals-and-sandbox", customOpenCode: "--auto"} {
		name := filepath.Base(ref)
		read := func(file string) string {
			t.Helper()
			data, err := os.ReadFile(filepath.Join(ref, file))
			if err != nil {
				t.Fatal(err)
			}
			return string(data)
		}
		var spec struct {
			Kind         string
			Capabilities []struct {
				Type   string
				Config struct{ Service string }
			}
		}
		if err := yaml.Unmarshal([]byte(read(name+".yaml")), &spec); err != nil || spec.Kind != "mixin" {
			t.Fatalf("%s: invalid mixin: %v", ref, err)
		}
		for _, c := range spec.Capabilities {
			if c.Type == "com.docker.sandbox/credential@1" {
				owners = append(owners, ref+":"+c.Config.Service)
			}
		}
		cli := strings.TrimSuffix(name, "-yolo")
		if !strings.Contains(read(name+".dockerfile"), "/usr/local/bin/"+cli) || !strings.Contains(read(cli), flag+" \"$@\"") {
			t.Errorf("missing %s wrapper", cli)
		}
	}
	if !slices.Equal(owners, []string{customCodex + ":openai"}) {
		t.Fatal(owners)
	}
	path := filepath.Join(customCodex, "codex")
	if err := os.WriteFile(path, []byte("local"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := prepareCustomKits(kits); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "local" || kits[0] != customCodex {
		t.Fatal("changed saved kit")
	}
	if !slices.Equal(kits, []string{filepath.Join(config, "dev/kits/codex-yolo"), filepath.Join(config, "dev/kits/opencode-yolo"), "sbx/github-cli:latest"}) {
		t.Fatal(kits)
	}
}

func TestCustomKitChoices(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	p, err := sharedKits()
	if err != nil {
		t.Fatal(err)
	}
	var refs []string
	for _, opt := range p.options() {
		refs = append(refs, opt.Value)
	}
	for _, ref := range []string{codexMixin, openCodeMixin, p.codex, p.openCode} {
		if !slices.Contains(refs, ref) {
			t.Errorf("missing %s", ref)
		}
	}
	for _, kits := range [][]string{{codexMixin, p.codex}, {openCodeMixin, p.openCode}, {openCodeMixin, p.codex}} {
		if p.validate("shell", kits) == nil {
			t.Errorf("accepted conflicting kits %v", kits)
		}
	}
	if p.validate("codex", []string{p.codex}) == nil || p.validate("opencode", []string{p.openCode}) == nil {
		t.Error("accepted duplicate agent")
	}
	if err := p.validate("shell", []string{codexMixin, p.openCode}); err != nil {
		t.Fatal(err)
	}
	if err := prepareCustomKits([]string{codexMixin}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Dir(p.codex)); !os.IsNotExist(err) {
		t.Fatal("selecting a stock kit installed custom kits")
	}
}
