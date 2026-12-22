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

func TestRuntimeOverridesLeaveProjectPortable(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	file := filepath.Join(dir, "sbxenv.yaml")
	source := "schemaVersion: '1'\nagent: codex\nworkspace: .\nports:\n  - sandbox: 3000\n  - sandbox: 4000\n    host: 8080\n"
	if err := os.WriteFile(file, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	env, err := readEnvironment(dir, file)
	if err != nil {
		t.Fatal(err)
	}
	data, err := env.Overlay(Registration{"store", "store.test", "127.77.0.1"})
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"hostIP: 127.77.0.1", "host: 3000", "host: 8080", "DEV_SANDBOX_DOMAIN: store.test"} {
		if !strings.Contains(string(data), s) {
			t.Fatal(s, string(data))
		}
	}
	if b, _ := os.ReadFile(file); string(b) != source {
		t.Fatal("project changed")
	}
}

// Docker can validate the generated files without starting the daemon.
func TestDockerEnvironmentPlan(t *testing.T) {
	if _, err := exec.LookPath("sbx"); err != nil {
		t.Skip("requires sbx env plan")
	}
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	project := filepath.Join(dir, "sbxenv.yaml")
	data, err := yaml.Marshal(document{Version: "1", Name: "store", Agent: "codex", Kits: []string{"sbx/github-cli:latest", "sbx/playwright:latest"}, Workspace: ".", Ports: []Port{{Sandbox: 3000}, {Sandbox: 4000, Host: 8080}}})
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(project, data, 0600); err != nil {
		t.Fatal(err)
	}
	env, err := readEnvironment(dir, project)
	if err != nil {
		t.Fatal(err)
	}
	override, err := env.Overlay(Registration{"store", "store.test", "127.77.0.1"})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "overlay.yaml")
	if err = os.WriteFile(path, override, 0600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("sbx", "env", "plan", "--name", "store", project, path)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	for _, want := range []string{"agent: codex", "sbx/github-cli:latest", "sbx/playwright:latest", "DEV_SANDBOX_NAME", "DEV_SANDBOX_DOMAIN", "store.test", "DEV_SANDBOX_IP", "hostIP: 127.77.0.1", "host: 3000", "host: 8080"} {
		if !strings.Contains(string(out), want) {
			t.Fatalf("missing %q in plan: %s", want, out)
		}
	}
}

func TestOneOffKitLaunch(t *testing.T) {
	d := document{Agent: "claude", Name: "demo", Workspace: "/project", Kits: []string{"sbx/github-cli:latest", "./my-kit"}}
	l := d.launchOptions()
	if !slices.Equal(l.flags, []string{"--kit", "sbx/github-cli:latest", "--kit", "./my-kit"}) || !slices.Equal(l.positionals, []string{"claude", "/project"}) {
		t.Fatalf("%+v", l)
	}
}
