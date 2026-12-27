package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/miekg/dns"
)

func TestEditDomain(t *testing.T) {
	db := registry(t)
	r, err := db.Reserve("store", "")
	if err != nil {
		t.Fatal(err)
	}
	if err = db.Activate(r); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Reserve("other", "taken"); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"", "invalid alias", "TAKEN"} {
		if db.changeDomain(r, bad) == nil {
			t.Fatalf("accepted %q", bad)
		}
	}
	if err = db.changeDomain(r, "Shop"); err != nil {
		t.Fatal(err)
	}
	got, err := db.Lookup(r.Name)
	if err != nil || got.Domain != "shop.test" || got.IP != r.IP || got.env()["DEV_SANDBOX_DOMAIN"] != "shop.test" {
		t.Fatal(got, err)
	}
	if len(db.Answer(new(dns.Msg).SetQuestion("shop.test.", dns.TypeA)).Answer) != 1 || len(db.Answer(new(dns.Msg).SetQuestion("store.test.", dns.TypeA)).Answer) != 0 {
		t.Fatal("DNS did not follow the new domain")
	}
	if db.changeDomain(r, "stale") == nil {
		t.Fatal("stale edit overwrote a newer change")
	}
}

func TestEditPortChoices(t *testing.T) {
	rows, err := records([]byte(`{"ports":[
 {"hostIP":"127.77.0.1","hostPort":8080,"sandboxPort":3000,"protocol":"tcp4"},
 {"host_ip":"127.77.0.1","host_port":4000,"sandbox_port":4000},
 {"hostIP":"127.77.0.1","hostPort":53,"sandboxPort":53,"protocol":"udp"},
 {"hostIP":"127.0.0.1","hostPort":9000,"sandboxPort":9000},
 {"hostIP":"127.77.0.1","hostPort":9999}]}`), "ports")
	if err != nil {
		t.Fatal(err)
	}
	if got := managedBindings(rows, "127.77.0.1"); !slices.Equal(got, []string{"8080:3000/tcp4", "4000:4000"}) {
		t.Fatal(got)
	}
	if _, err := parsePorts("3000, 8080:70000"); err == nil {
		t.Fatal("invalid port accepted")
	}
}

func TestSandboxDetails(t *testing.T) {
	boxes, err := ReadInventory([]byte(`[{"name":"store","status":"running","agent":"codex","kits":["sbx/github-cli:latest",{"ref":"org/tool"}]}]`))
	if err != nil {
		t.Fatal(err)
	}
	e := entry{Registration: Registration{"store", "shop.test", "127.77.0.1"}, active: true, kits: []string{"fallback"}}
	i := sandboxItem(boxes[0], e)
	for _, want := range []string{"store", "codex", "running", "shop.test", "127.77.0.1", "sbx/github-cli:latest", "org/tool"} {
		if !strings.Contains(i.FilterValue(), want) {
			t.Fatal(i, want)
		}
	}
	if i.value != "store" || strings.Contains(i.description, "fallback") {
		t.Fatal(i)
	}
}

func TestUnnamedLaunchAndKitFallback(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	t.Chdir(dir)
	if err := os.WriteFile(filepath.Join(dir, "sbx"), []byte(`#!/bin/sh
case "$1" in
 ls) if test -f created; then echo '[{"name":"shop"},{"name":"shop-2"}]'; else echo '[{"name":"shop"}]'; fi;;
 run) test "$3" = shop-2 && touch created;;
 *) exit 3;;
esac
`), 0700); err != nil {
		t.Fatal(err)
	}
	db := registry(t)
	app := App{db: db, requireDNS: func(Config) error { return nil }}
	if err := app.RunSandbox([]string{"run", "--kit", "tools", "--kit=extra", "codex", "/tmp/Shop"}); err != nil {
		t.Fatal(err)
	}
	entries, err := db.entries()
	if err != nil || len(entries) != 1 || entries[0].Name != "shop-2" || !strings.Contains(sandboxItem(Sandbox{Name: "shop-2"}, entries[0]).Description(), "tools, extra") {
		t.Fatal(entries, err)
	}
	if err = db.Release(entries[0].Registration); err != nil {
		t.Fatal(err)
	}
	var count int
	if err = db.QueryRow("SELECT count(*) FROM sandbox_kits").Scan(&count); err != nil || count != 0 {
		t.Fatal(count, err)
	}
}
