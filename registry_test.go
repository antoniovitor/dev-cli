package main

import (
	"fmt"
	"path/filepath"
	"testing"
)

func registry(t *testing.T) *Registry {
	t.Helper()
	db, err := OpenRegistry(filepath.Join(t.TempDir(), "dev.db"), "127.77.0.0/16", "test")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func TestReservationLifecycle(t *testing.T) {
	db := registry(t)
	r, err := db.Reserve("Store", "auth")
	if err != nil || r.Domain != "auth.test" || r.IP != "127.77.0.1" {
		t.Fatal(r, err)
	}
	if _, err := db.Lookup("Store"); err == nil {
		t.Fatal("pending name visible")
	}
	if _, err := db.Reserve("other", "AUTH"); err == nil {
		t.Fatal("domain collision allowed")
	}
	if err := db.Activate(r); err != nil {
		t.Fatal(err)
	}
	if got, err := db.Lookup("Store"); err != nil || got != r {
		t.Fatal(got, err)
	}
	if err := db.Release(r); err != nil {
		t.Fatal(err)
	}
	next, err := db.Reserve("other", "")
	if err != nil || next.IP != r.IP {
		t.Fatal(next, err)
	}
}

func TestConcurrentReservations(t *testing.T) {
	db := registry(t)
	results := make(chan string, 10)
	for i := range 10 {
		go func() {
			r, err := db.Reserve(fmt.Sprintf("box-%d", i), "")
			if err != nil {
				t.Error(err)
			}
			results <- r.IP
		}()
	}
	seen := map[string]bool{}
	for range 10 {
		ip := <-results
		if ip == "" || seen[ip] {
			t.Errorf("duplicate or missing address %s", ip)
		}
		seen[ip] = true
	}
}
