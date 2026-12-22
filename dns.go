package main

import (
	"database/sql"
	"errors"
	"net"
	"strings"
	"time"

	"github.com/miekg/dns"
)

const dnsIP = "192.0.2.53"
const dnsAddr = dnsIP + ":1053"

func (db *Registry) Answer(q *dns.Msg) *dns.Msg {
	m := new(dns.Msg).SetReply(q)
	if len(q.Question) != 1 || q.Opcode != dns.OpcodeQuery {
		m.Rcode = dns.RcodeFormatError
		return m
	}
	question := q.Question[0]
	name := strings.TrimSuffix(strings.ToLower(question.Name), ".")
	if question.Qclass != dns.ClassINET || !(name == db.suffix || strings.HasSuffix(name, "."+db.suffix)) {
		m.Rcode = dns.RcodeRefused
		return m
	}
	m.Authoritative = true
	var ip string
	err := db.QueryRow("SELECT ip FROM registrations WHERE domain=? AND active=1", name).Scan(&ip)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		m.Rcode = dns.RcodeNameError
	case err != nil:
		m.Rcode = dns.RcodeServerFailure
	case question.Qtype == dns.TypeA:
		m.Answer = []dns.RR{&dns.A{Hdr: dns.RR_Header{Name: question.Name, Rrtype: dns.TypeA, Class: dns.ClassINET, Ttl: 1}, A: net.ParseIP(ip).To4()}}
	}
	return m
}

func serveDNS(cfg Config) error {
	db, err := OpenRegistry(cfg.path, cfg.Domains.Network, cfg.Domains.Suffix)
	if err != nil {
		return err
	}
	defer db.Close()
	handler := dns.HandlerFunc(func(w dns.ResponseWriter, q *dns.Msg) {
		host, _, err := net.SplitHostPort(w.RemoteAddr().String())
		if err != nil || (!net.ParseIP(host).IsLoopback() && host != dnsIP) {
			return
		}
		_ = w.WriteMsg(db.Answer(q))
	})
	failures := make(chan error, 2)
	for _, network := range []string{"tcp4", "udp4"} {
		s := &dns.Server{Addr: dnsAddr, Net: network, Handler: handler}
		go func() { failures <- s.ListenAndServe() }()
	}
	return <-failures
}

func dnsReady(cfg Config) bool {
	q := new(dns.Msg).SetQuestion("healthcheck."+cfg.Domains.Suffix+".", dns.TypeA)
	m, _, err := (&dns.Client{Timeout: 300 * time.Millisecond}).Exchange(q, dnsAddr)
	return err == nil && m.Authoritative && (m.Rcode == dns.RcodeNameError || m.Rcode == dns.RcodeSuccess)
}

func ensureDNS(cfg Config) error {
	if dnsReady(cfg) {
		return nil
	}
	if _, err := output("systemctl", "--user", "start", "dev-dns.service"); err == nil {
		for range 20 {
			if dnsReady(cfg) {
				return nil
			}
			time.Sleep(100 * time.Millisecond)
		}
	}
	return errors.New("local DNS unavailable (run dev setup, dev service start or dev doctor)")
}
