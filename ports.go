package main

import (
	"errors"
	"fmt"
	"net"
	"net/netip"
	"strconv"
	"strings"
)

type Port struct {
	Sandbox  int    `yaml:"sandbox"`
	Host     int    `yaml:"host,omitempty"`
	IP       string `yaml:"hostIP,omitempty"`
	Protocol string `yaml:"protocol,omitempty"`
}

func ParsePort(spec, ip string) (Port, error) {
	base, proto, _ := strings.Cut(spec, "/")
	parts := strings.Split(base, ":")
	p := Port{IP: ip, Protocol: strings.ToLower(proto)}
	if len(parts) > 3 {
		return p, errors.New("expected [IP:][HOST:]PORT[/tcp4]")
	}
	if len(parts) == 3 {
		p.IP = parts[0]
	}
	var err error
	p.Sandbox, err = strconv.Atoi(parts[len(parts)-1])
	if err != nil {
		return p, err
	}
	p.Host = p.Sandbox
	if len(parts) >= 2 {
		p.Host, err = strconv.Atoi(parts[len(parts)-2])
		if err != nil || p.Host == 0 {
			return p, fmt.Errorf("invalid host port %q", spec)
		}
	}
	return p.bind(ip)
}

func (p Port) bind(ip string) (Port, error) {
	if p.Host == 0 {
		p.Host = p.Sandbox
	}
	if p.Host < 1 || p.Host > 65535 || p.Sandbox < 1 || p.Sandbox > 65535 {
		return p, errors.New("ports must be between 1 and 65535")
	}
	if p.IP != "" {
		addr, err := netip.ParseAddr(p.IP)
		if err != nil || !addr.Is4() || !addr.IsLoopback() {
			return p, errors.New("only IPv4 loopback bindings are allowed")
		}
	}
	p.Protocol = strings.ToLower(p.Protocol)
	if p.Protocol != "" && p.Protocol != "tcp" && p.Protocol != "tcp4" {
		return p, errors.New("expected an IPv4 TCP port")
	}
	p.IP = ip
	return p, nil
}

func (p Port) String() string {
	v := fmt.Sprintf("%s:%d:%d", p.IP, p.Host, p.Sandbox)
	if p.Protocol != "" {
		v += "/" + p.Protocol
	}
	return v
}

func (p Port) check() error {
	address := net.JoinHostPort(p.IP, strconv.Itoa(p.Host))
	l, err := net.Listen("tcp4", address)
	if err != nil {
		return fmt.Errorf("%s unavailable, try a different host port with -p HOST:%d: %w", address, p.Sandbox, err)
	}
	return l.Close()
}
