package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/miekg/dns"
)

// Drive the public CLI with a local sbx boundary. These tests need no user
// services and never create or remove real sandboxes.
func TestReconciliationAndExec(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_STATE_HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	t.Setenv("INVENTORY", filepath.Join(dir, "inventory"))
	db, err := OpenRegistry(filepath.Join(dir, "dev", "dev.db"), "127.77.0.0/16", "test")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	r, err := db.Reserve("feature", "shop")
	if err != nil {
		t.Fatal(err)
	}
	if err = db.Activate(r); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(dir, "sbx"), []byte(`#!/bin/sh
case "$1" in
 ls) cat "$INVENTORY";;
 exec|port) printf '%s\n' "$@";;
 *) exit 17;;
esac
`), 0700); err != nil {
		t.Fatal(err)
	}
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cli := func(args ...string) (string, error) {
		cmd := exec.Command(bin, append([]string{"-test.run=^TestCLIProcess$", "--"}, args...)...)
		cmd.Env = append(os.Environ(), "DEV_CLI_TEST=1")
		b, err := cmd.CombinedOutput()
		return string(b), err
	}
	if _, err = cli("domains", "sync"); err == nil {
		t.Fatal("unavailable inventory must not report success")
	}
	if _, err = db.Lookup("feature"); err != nil {
		t.Fatal("lost registration during outage")
	}
	out, err := cli("sbx", "exec", "feature", "env")
	if err != nil || !strings.Contains(out, "DEV_SANDBOX_DOMAIN=shop.test") || !strings.Contains(out, "DEV_SANDBOX_IP=127.77.0.1") {
		t.Fatal(out, err)
	}
	out, err = cli("sbx", "port", "unpublish", "feature", "8080:3000")
	if err != nil || !strings.Contains(out, "127.77.0.1:8080:3000") {
		t.Fatal(out, err)
	}
	if err = os.WriteFile(os.Getenv("INVENTORY"), []byte("[]"), 0600); err != nil {
		t.Fatal(err)
	}
	if out, err = cli("domains", "sync"); err != nil {
		t.Fatal(out, err)
	}
	if _, err = db.Lookup("feature"); err == nil {
		t.Fatal("stale registration")
	}
}

func TestRegistrationWhileAttached(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	t.Setenv("FIXTURE", dir)
	// Hold the agent session open until the test has resolved its hostname.
	if err := os.WriteFile(filepath.Join(dir, "sbx"), []byte(`#!/bin/sh
case "$1" in
 ls) if test -f "$FIXTURE/created"; then echo '[{"name":"api","status":"running"}]'; else echo '[]'; fi;;
 run)
   printf '%s\n' "$@" > "$FIXTURE/launch"
   touch "$FIXTURE/created"
   for i in $(seq 1 100); do test -f "$FIXTURE/done" && exit 0; sleep .05; done
   exit 9;;
 port) printf '%s\n' "$@" > "$FIXTURE/ports";;
 *) exit 19;;
esac
`), 0700); err != nil {
		t.Fatal(err)
	}
	db := registry(t)
	app := &App{db: db, requireDNS: func(Config) error { return nil }}
	done := make(chan error, 1)
	go func() { done <- app.RunSandbox([]string{"run", "--name", "api", "--domain", "shop", "codex", "."}) }()
	q := new(dns.Msg).SetQuestion("shop.test.", dns.TypeA)
	deadline := time.Now().Add(4 * time.Second)
	for len(db.Answer(q).Answer) == 0 && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if err := os.WriteFile(filepath.Join(dir, "done"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if time.Now().After(deadline) {
		t.Fatal("registration unavailable during attached session")
	}
	data, err := os.ReadFile(filepath.Join(dir, "launch"))
	if err != nil || !strings.Contains(string(data), "DEV_SANDBOX_DOMAIN=shop.test") {
		t.Fatal(string(data), err)
	}
	if err = app.RunSandbox([]string{"run", "--name", "api", "-p", "8080:3000"}); err != nil {
		t.Fatal(err)
	}
	data, err = os.ReadFile(filepath.Join(dir, "ports"))
	if err != nil || string(data) != "port\npublish\napi\n127.77.0.1:8080:3000\n" {
		t.Fatal(string(data), err)
	}
	if err = app.RunSandbox([]string{"run", "--name", "api", "--domain", "other"}); err == nil {
		t.Fatal("conflicting alias accepted")
	}
}

func TestSyncPreservesLiveReservations(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	if err := os.WriteFile(filepath.Join(dir, "sbx"), []byte("#!/bin/sh\necho '[]'\n"), 0700); err != nil {
		t.Fatal(err)
	}
	db := registry(t)
	for _, name := range []string{"stale", "live"} {
		if _, err := db.Reserve(name, ""); err != nil {
			t.Fatal(err)
		}
	}
	// This PID exceeds Linux's maximum PID.
	if _, err := db.Exec("UPDATE registrations SET owner=2147483647 WHERE name='stale'"); err != nil {
		t.Fatal(err)
	}
	if err := (&App{db: db}).sync(); err != nil {
		t.Fatal(err)
	}
	entries, err := db.entries()
	if err != nil || len(entries) != 1 || entries[0].Name != "live" || entries[0].active {
		t.Fatalf("expected only the pending live reservation, got %+v, %v", entries, err)
	}
}
