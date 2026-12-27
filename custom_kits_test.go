package main

import (
	"os"
	"os/exec"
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
			Provides     []string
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
		if ref == customOpenCode {
			if len(spec.Provides) != 1 || !strings.HasPrefix(spec.Provides[0], "opencode@") {
				t.Fatal("missing OpenCode version")
			}
			version := strings.TrimPrefix(spec.Provides[0], "opencode@")
			if !strings.Contains(read(name+".dockerfile"), "COPY --from=docker.io/sbx/opencode-mixin:"+version+" ") {
				t.Fatal("OpenCode must use the matching Docker mixin binary")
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

func TestCodexManagedLogin(t *testing.T) {
	data, err := customKits.ReadFile("config/kits/codex-yolo/codex-yolo.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var spec struct {
		Capabilities []struct {
			Config struct {
				OAuth struct {
					Sentinels struct {
						AccessToken string `yaml:"accessToken"`
					}
				}
				Install []struct{ Command string }
			}
		}
	}
	if err := yaml.Unmarshal(data, &spec); err != nil {
		t.Fatal(err)
	}
	var token, script string
	for _, capability := range spec.Capabilities {
		if value := capability.Config.OAuth.Sentinels.AccessToken; value != "" {
			token = value
		}
		for _, step := range capability.Config.Install {
			script += step.Command
		}
	}
	if token == "" || script == "" {
		t.Fatal("missing OAuth proxy or install hook")
	}
	for _, mode := range []string{"oauth", "apikey", "none"} {
		t.Run(mode, func(t *testing.T) {
			home := t.TempDir()
			cmd := exec.Command("sh", "-c", script)
			cmd.Env = []string{"HOME=" + home, "SBX_CRED_OPENAI_MODE=" + mode}
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("%v: %s", err, out)
			}
			auth, err := os.ReadFile(filepath.Join(home, ".codex/auth.json"))
			if mode == "none" {
				if !os.IsNotExist(err) {
					t.Fatal("unexpected managed login")
				}
				return
			}
			if err != nil || !strings.Contains(string(auth), "proxy-managed") {
				t.Fatal("missing managed login")
			}
			cfg, err := os.ReadFile(filepath.Join(home, ".codex/config.toml"))
			if err != nil || strings.Contains(string(cfg), token) != (mode == "oauth") {
				t.Fatal("wrong provider for credential mode")
			}
		})
	}
}
