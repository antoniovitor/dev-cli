package main

import "testing"

func TestPublishedPorts(t *testing.T) {
	for spec, want := range map[string]string{"3000": "127.77.0.1:3000:3000", "8080:3000": "127.77.0.1:8080:3000", "127.0.0.1:4000:3000/tcp4": "127.77.0.1:4000:3000/tcp4", "0": "", "65536": "", "0.0.0.0:80:80": "", "22/udp": "", "[::]:80:80": ""} {
		p, err := ParsePort(spec, "127.77.0.1")
		if want == "" {
			if err == nil {
				t.Error("accepted", spec)
			}
			continue
		}
		if err != nil || p.String() != want {
			t.Error(spec, p, err)
		}
	}
}
