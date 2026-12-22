package main

import (
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const routePath = "/etc/systemd/system/dev-dns-route.service"
const marker = "# Managed by dev-cli\n"

func run(command string, args ...string) error {
	c := exec.Command(command, args...)
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
	return c.Run()
}

func owned(path string) (bool, error) {
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !strings.HasPrefix(string(b), marker) {
		return false, fmt.Errorf("refusing to replace unrelated file %s", path)
	}
	return true, nil
}

func service(cfg Config, action string, args []string, purge bool) error {
	if action == "service" {
		if len(args) != 1 {
			return errors.New("usage: dev service start|stop|restart|status")
		}
		switch args[0] {
		case "serve":
			return serveDNS(cfg)
		case "start", "stop", "restart", "status":
			return run("systemctl", "--user", args[0], "dev-dns.service")
		default:
			return errors.New("unknown service operation")
		}
	}
	if len(args) > 0 {
		return errors.New("unexpected arguments")
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	unit := filepath.Join(dir, "systemd/user/dev-dns.service")
	hasUnit, err := owned(unit)
	if err != nil {
		return err
	}
	hasRoute, err := owned(routePath)
	if err != nil {
		return err
	}
	if action == "teardown" {
		if purge && !confirm("Permanently delete the dev registration database?") {
			return errors.New("cancelled")
		}
		if hasUnit {
			if err = run("systemctl", "--user", "disable", "--now", "dev-dns.service"); err != nil {
				return err
			}
			if err = os.Remove(unit); err != nil {
				return err
			}
			if err = run("systemctl", "--user", "daemon-reload"); err != nil {
				return err
			}
		}
		if hasRoute {
			if err = run("sudo", "systemctl", "disable", "--now", "dev-dns-route.service"); err != nil {
				return err
			}
			if err = run("sudo", "rm", "--", routePath); err != nil {
				return err
			}
			if err = run("sudo", "systemctl", "daemon-reload"); err != nil {
				return err
			}
		}
		if purge {
			for _, ext := range []string{"", "-wal", "-shm"} {
				if err = os.Remove(cfg.path + ext); err != nil && !os.IsNotExist(err) {
					return err
				}
			}
			return os.RemoveAll(filepath.Join(filepath.Dir(cfg.path), "overrides"))
		}
		return nil
	}
	if !hasRoute {
		if _, err = net.InterfaceByName("dev-dns0"); err == nil {
			return errors.New("dev-dns0 is already in use")
		}
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if strings.ContainsAny(exe, "%\\\"$\n\r") {
		return errors.New("install dev in a path without special characters")
	}
	// Keep the privileged unit independent of the developer's binary and home.
	route := marker + `[Unit]
Description=Route sandbox DNS queries to the local dev resolver
After=systemd-resolved.service
Requires=systemd-resolved.service
PartOf=systemd-resolved.service
[Service]
Type=oneshot
RemainAfterExit=yes
ExecStart=/usr/bin/ip link add dev-dns0 type dummy
ExecStart=/usr/bin/ip address add 192.0.2.53/32 dev dev-dns0
ExecStart=/usr/bin/ip link set dev-dns0 up
ExecStart=/usr/bin/resolvectl dns dev-dns0 192.0.2.53:1053
ExecStart=/usr/bin/resolvectl default-route dev-dns0 no
ExecStart=/usr/bin/resolvectl domain dev-dns0 ~` + cfg.Domains.Suffix + `
ExecStop=/usr/bin/ip link delete dev-dns0
[Install]
WantedBy=multi-user.target
`
	user := marker + `[Unit]
Description=Resolve local development sandbox names
[Service]
ExecStart="` + exe + `" service serve
Restart=on-failure
RestartSec=3s
NoNewPrivileges=yes
[Install]
WantedBy=default.target
`
	if err = os.MkdirAll(filepath.Dir(unit), 0700); err != nil {
		return err
	}
	if err = os.WriteFile(unit, []byte(user), 0600); err != nil {
		return err
	}
	// Never execute a user-writable script as root.
	install := exec.Command("sudo", "install", "-m", "0644", "/dev/stdin", routePath)
	install.Stdin = strings.NewReader(route)
	install.Stderr = os.Stderr
	if err = install.Run(); err != nil {
		return err
	}
	for _, args := range [][]string{
		{"sudo", "systemctl", "daemon-reload"}, {"sudo", "systemctl", "enable", "dev-dns-route.service"}, {"sudo", "systemctl", "restart", "dev-dns-route.service"},
		{"systemctl", "--user", "daemon-reload"}, {"systemctl", "--user", "enable", "dev-dns.service"}, {"systemctl", "--user", "restart", "dev-dns.service"},
	} {
		if err = run(args[0], args[1:]...); err != nil {
			return err
		}
	}
	return ensureDNS(cfg)
}
