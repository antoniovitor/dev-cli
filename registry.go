package main

import (
	"database/sql"
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	_ "github.com/mattn/go-sqlite3"
	"github.com/pelletier/go-toml/v2"
)

type Config struct {
	Domains struct{ Suffix, Network string }
	Sandbox struct {
		Agent string
		Kits  []string
		Ports []int
		Save  bool `toml:"save_config"`
	}
	path string
}

func configuration() (Config, error) {
	var cfg Config
	cfg.Domains.Suffix = "test"
	cfg.Domains.Network = "127.77.0.0/16"
	cfg.Sandbox.Agent = "codex"
	cfg.Sandbox.Save = true
	home, err := os.UserHomeDir()
	if err != nil {
		return cfg, err
	}
	state := os.Getenv("XDG_STATE_HOME")
	if state == "" {
		state = filepath.Join(home, ".local", "state")
	}
	cfg.path = filepath.Join(state, "dev", "dev.db")
	dir, err := os.UserConfigDir()
	if err != nil {
		return cfg, err
	}
	data, err := os.ReadFile(filepath.Join(dir, "dev", "config.toml"))
	if err == nil {
		if err = toml.Unmarshal(data, &cfg); err != nil {
			return cfg, err
		}
	} else if !os.IsNotExist(err) {
		return cfg, err
	}
	cfg.Domains.Suffix = strings.ToLower(strings.TrimPrefix(cfg.Domains.Suffix, "."))
	if !hostname(cfg.Domains.Suffix) {
		return cfg, errors.New("invalid DNS suffix")
	}
	return cfg, nil
}

var label = regexp.MustCompile("^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$")

func hostname(s string) bool {
	if len(s) > 253 {
		return false
	}
	for _, part := range strings.Split(s, ".") {
		if !label.MatchString(part) {
			return false
		}
	}
	return true
}

type Registration struct {
	Name   string `json:"name"`
	Domain string `json:"domain"`
	IP     string `json:"ip"`
}
type Registry struct {
	*sql.DB
	pool   netip.Prefix
	suffix string
}

func OpenRegistry(path, network, suffix string) (*Registry, error) {
	pool, err := netip.ParsePrefix(network)
	if err != nil || !pool.Addr().Is4() || !pool.Addr().IsLoopback() || pool.Bits() < 8 || pool.Bits() > 30 || !hostname(suffix) {
		return nil, errors.New("use an IPv4 loopback pool (/8 through /30) and valid DNS suffix")
	}
	if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return nil, err
	}
	uri := url.URL{Scheme: "file", Path: path}
	db, err := sql.Open("sqlite3", uri.String()+"?_foreign_keys=on&_busy_timeout=5000&_txlock=immediate&_journal_mode=WAL")
	if err != nil {
		return nil, err
	}
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS registrations(
 name TEXT PRIMARY KEY, domain TEXT UNIQUE NOT NULL, ip TEXT UNIQUE NOT NULL,
 active INTEGER NOT NULL DEFAULT 0, owner INTEGER NOT NULL,
 project TEXT NOT NULL DEFAULT '', envfile TEXT NOT NULL DEFAULT ''
 ); CREATE TABLE IF NOT EXISTS sandbox_kits(
 name TEXT PRIMARY KEY REFERENCES registrations(name) ON DELETE CASCADE, kits TEXT NOT NULL
 )`)
	if err != nil {
		db.Close()
		return nil, err
	}
	return &Registry{db, pool.Masked(), suffix}, nil
}

func (db *Registry) Lookup(name string) (r Registration, err error) {
	err = db.QueryRow("SELECT name,domain,ip FROM registrations WHERE name=? AND active=1", name).Scan(&r.Name, &r.Domain, &r.IP)
	return
}

func (db *Registry) Reserve(name, alias string) (Registration, error) {
	if alias == "" {
		alias = name
	}
	r := Registration{Name: name, Domain: strings.ToLower(alias) + "." + db.suffix}
	if !hostname(r.Domain) || !hostname(strings.ToLower(name)) || len(name) > 63 || len(name) < 2 {
		return r, errors.New("invalid sandbox name or domain")
	}
	tx, err := db.Begin()
	if err != nil {
		return r, err
	}
	defer tx.Rollback()
	rows, err := tx.Query("SELECT ip FROM registrations")
	if err != nil {
		return r, err
	}
	used := map[string]bool{}
	for rows.Next() {
		var ip string
		if err = rows.Scan(&ip); err != nil {
			rows.Close()
			return r, err
		}
		used[ip] = true
	}
	if err = rows.Err(); err != nil {
		return r, err
	}
	for ip := db.pool.Addr().Next(); db.pool.Contains(ip.Next()); ip = ip.Next() {
		if used[ip.String()] || ip.String() == "127.0.0.1" || ip.String() == "127.0.0.53" || ip.String() == "127.0.0.54" {
			continue
		}
		r.IP = ip.String()
		_, err = tx.Exec("INSERT INTO registrations(name,domain,ip,owner) VALUES(?,?,?,?)", name, r.Domain, r.IP, os.Getpid())
		if err != nil {
			return r, fmt.Errorf("reserve %s for %s: %w", r.Domain, name, err)
		}
		return r, tx.Commit()
	}
	return r, errors.New("no free sandbox addresses")
}
func (db *Registry) Activate(r Registration) error {
	result, err := db.Exec("UPDATE registrations SET active=1 WHERE name=? AND ip=? AND domain=?", r.Name, r.IP, r.Domain)
	if err != nil {
		return err
	}
	if n, err := result.RowsAffected(); err != nil || n != 1 {
		return errors.New("reservation lost")
	}
	return nil
}
func (db *Registry) Release(r Registration) error {
	_, err := db.Exec("DELETE FROM registrations WHERE name=? AND ip=? AND domain=?", r.Name, r.IP, r.Domain)
	return err
}
