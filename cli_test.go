package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestProjectList(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_STATE_HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	t.Setenv("PROJECT", dir)
	if err := os.MkdirAll(filepath.Join(dir, ".git"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "src"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Chdir(filepath.Join(dir, "src"))
	if err := os.WriteFile(filepath.Join(dir, "sbx"), []byte(`#!/bin/sh
[ "$1" = ls ] || exit 19
printf '[{"name":"store","workspace":"%s","status":"stopped"},{"name":"other","workspace":"/elsewhere"}]' "$PROJECT"
`), 0700); err != nil {
		t.Fatal(err)
	}
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(bin, "-test.run=^TestCLIProcess$", "--", "list", "--json")
	cmd.Env = append(os.Environ(), "DEV_CLI_TEST=1")
	out, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(out), `"store"`) || strings.Contains(string(out), "other") {
		t.Fatalf("%v %s", err, out)
	}
}

func TestCLIProcess(t *testing.T) {
	if os.Getenv("DEV_CLI_TEST") != "1" {
		return
	}
	os.Args = append([]string{"dev"}, os.Args[3:]...)
	main()
	os.Exit(0)
}

func TestProjectLaunch(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_STATE_HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	if err := os.Mkdir(filepath.Join(dir, ".git"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	if err := os.WriteFile(filepath.Join(dir, "sbx"), []byte(`#!/bin/sh
case "$1" in
 ls) printf '%s' "$BOXES";;
 run) printf 'resume %s %s' "$2" "$3";;
 *) exit 19;;
esac
`), 0700); err != nil {
		t.Fatal(err)
	}
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	first := `{"name":"shop","workspace":"` + dir + `","status":"stopped"}`
	second := `{"name":"cart","workspace":"` + dir + `","status":"running"}`
	for _, tc := range []struct {
		scenario, inventory, want string
		args                      []string
		fail                      bool
	}{
		{"none", "[]", "creation wizard needs a terminal", nil, true},
		{"one", "[" + first + "]", "resume --name shop", nil, false},
		{"multiple", "[" + first + "," + second + "]", "multiple sandboxes", nil, true},
		{"explicit", "[" + first + "," + second + "]", "resume --name cart", []string{"--name", "cart"}, false},
		{"wrong project", "[" + first + "]", "not a sandbox for", []string{"--name", "cart"}, true},
	} {
		t.Run(tc.scenario, func(t *testing.T) {
			cmd := exec.Command(bin, append([]string{"-test.run=^TestCLIProcess$", "--"}, tc.args...)...)
			cmd.Env = append(os.Environ(), "DEV_CLI_TEST=1", "BOXES="+tc.inventory)
			out, err := cmd.CombinedOutput()
			if (err != nil) != tc.fail || !strings.Contains(string(out), tc.want) {
				t.Fatalf("%v: %s", err, out)
			}
		})
	}
}
