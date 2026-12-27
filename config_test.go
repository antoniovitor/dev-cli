package main

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestProjectConfigRoundTrip(t *testing.T) {
	data := []byte(`# shared
schemaVersion: "1"
name: shop
agent: claude
kits: [./custom, sbx/github-cli:latest]
workspace: ./app
additionalWorkspaces: [{path: ../lib, mode: ro}]
ports: [{sandbox: 4000, host: 8080, protocol: tcp4}, {sandbox: 3000}]
env: {Z: last, A: first=1}
custom: keep
`)
	var cfg Config
	cfg.Sandbox.Agent = "codex"
	cfg.Sandbox.Ports = []int{9000}
	before, err := projectDefaults("/project", cfg, data)
	want := projectAnswers{name: "shop", agent: "claude", kits: []string{"./custom", "sbx/github-cli:latest"}, workspace: "./app", extra: "../lib", ports: "8080:4000/tcp4, 3000", vars: "A=first=1, Z=last"}
	if err != nil || !reflect.DeepEqual(before, want) {
		t.Fatalf("%v: %+v", err, before)
	}
	unchanged := before
	unchanged.kits = []string{"sbx/github-cli:latest", "./custom"}
	got, err := updateProjectConfig(data, before, unchanged)
	if err != nil || !bytes.Equal(data, got) {
		t.Fatalf("%v: %s", err, got)
	}

	after := projectAnswers{name: "store", agent: "shell", workspace: ".", extra: "../lib, ../other", vars: "B=2", ports: "9000:5000"}
	got, err = updateProjectConfig(data, before, after)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"# shared", "custom: keep", "mode: ro"} {
		if !strings.Contains(string(got), s) {
			t.Fatalf("missing %q in %s", s, got)
		}
	}
	reloaded, err := projectDefaults("/project", cfg, got)
	after.kits = []string{}
	if err != nil || !reflect.DeepEqual(reloaded, after) {
		t.Fatalf("%v: %+v", err, reloaded)
	}
}

func TestNewProjectConfig(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	var cfg Config
	cfg.Sandbox.Agent = "opencode"
	cfg.Sandbox.Kits = []string{"./kit"}
	cfg.Sandbox.Ports = []int{3000}
	defaults, err := projectDefaults(dir, cfg, nil)
	if err != nil {
		t.Fatal(err)
	}
	data, err := updateProjectConfig(nil, defaults, defaults)
	if err != nil {
		t.Fatal(err)
	}
	var d document
	if err = yaml.Unmarshal(data, &d); err != nil || d.Version != "1" || d.Name != nextName(dir, nil) || d.Workspace != "." || d.Agent != "opencode" {
		t.Fatalf("%v: %s", err, data)
	}
	path := filepath.Join(dir, "sbxenv.yaml")
	if err = saveProjectConfig(path, nil, data); err != nil {
		t.Fatal(err)
	}
	e, err := readEnvironment(dir, path)
	if err != nil || len(e.kits) != 1 || e.kits[0] != "./kit" || len(e.ports) != 1 || e.ports[0].Sandbox != 3000 {
		t.Fatalf("%v: %+v", err, e)
	}
}

func TestConfigRejectsInvalidAnswers(t *testing.T) {
	for _, a := range []projectAnswers{{ports: "0"}, {vars: "DEV_SANDBOX_NAME=bad"}, {vars: "missing"}} {
		if _, err := updateProjectConfig(nil, projectAnswers{}, a); err == nil {
			t.Fatalf("accepted %+v", a)
		}
	}
}

func TestConfigPreservesConcurrentChanges(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sbxenv.yaml")
	current := []byte("agent: claude\n")
	if err := os.WriteFile(path, current, 0644); err != nil {
		t.Fatal(err)
	}
	for _, old := range [][]byte{nil, []byte("agent: codex\n")} {
		if err := saveProjectConfig(path, old, []byte("agent: shell\n")); err == nil {
			t.Fatal("overwrote concurrent edit")
		}
	}
	if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, current) {
		t.Fatalf("%v: %s", err, got)
	}
}
