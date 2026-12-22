package main

import (
	"github.com/miekg/dns"
	"testing"
)

func TestDNSVisibility(t *testing.T) {
	db := registry(t)
	r, err := db.Reserve("store", "")
	if err != nil {
		t.Fatal(err)
	}
	q := new(dns.Msg).SetQuestion("Store.test.", dns.TypeA)
	if m := db.Answer(q); m.Rcode != dns.RcodeNameError {
		t.Fatal(m)
	}
	if err = db.Activate(r); err != nil {
		t.Fatal(err)
	}
	if m := db.Answer(q); len(m.Answer) != 1 || m.Answer[0].(*dns.A).A.String() != "127.77.0.1" {
		t.Fatal(m)
	}
	q.SetQuestion("store.test.", dns.TypeAAAA)
	if m := db.Answer(q); m.Rcode != dns.RcodeSuccess || len(m.Answer) != 0 {
		t.Fatal(m)
	}
	q.SetQuestion("example.com.", dns.TypeA)
	if m := db.Answer(q); m.Rcode != dns.RcodeRefused {
		t.Fatal(m)
	}
}
