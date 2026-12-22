package main

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

// Opt-in only. Use disposable, mountless sandboxes with unique names.
func TestLive(t *testing.T) {
	if os.Getenv("DEV_LIVE") != "1" {
		t.Skip("make live requires a configured Docker session")
	}
	checkEndpoints(t, false)
}

// TestLiveDomains exercises the real wrapper, DNS service, and host resolver.
func TestLiveDomains(t *testing.T) {
	if os.Getenv("DEV_LIVE_DOMAINS") != "1" {
		t.Skip("run make live-domains after dev setup")
	}
	checkEndpoints(t, true)
}

func checkEndpoints(t *testing.T, managed bool) {
	port := strconv.Itoa(25000 + os.Getpid()%10000)
	client := http.Client{Transport: &http.Transport{DisableKeepAlives: true}, Timeout: time.Second}
	command := func(args ...string) *exec.Cmd {
		if managed {
			return exec.Command("./bin/dev", append([]string{"sbx"}, args...)...)
		}
		return exec.Command("sbx", args...)
	}
	call := func(args ...string) string {
		t.Helper()
		cmd := command(args...)
		cmd.Stderr = os.Stderr
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("%s: %v", cmd, err)
		}
		return strings.TrimSpace(string(out))
	}
	endpoints := map[string]string{}
	addresses := map[string]bool{}
	for i := 1; i <= 2; i++ {
		name := fmt.Sprintf("dev-check-%d-%d", time.Now().UnixNano(), i)
		ip := fmt.Sprintf("127.77.0.%d", i)
		host := net.JoinHostPort(ip, port)
		binding := host + ":3000"
		if managed {
			binding = port
		}
		call("create", "--name", name, "-p", binding, "shell")
		t.Cleanup(func() {
			if out, err := command("rm", "--force", name).CombinedOutput(); err != nil {
				t.Errorf("remove %s: %v %s", name, err, out)
			}
		})
		call("run", "-d", "--name", name)
		guestPort := "3000"
		if managed {
			guestPort = port
			cfg, err := configuration()
			if err != nil {
				t.Fatal(err)
			}
			domain := name + "." + cfg.Domains.Suffix
			values := strings.Fields(call("exec", name, "printenv", "DEV_SANDBOX_NAME", "DEV_SANDBOX_DOMAIN", "DEV_SANDBOX_IP"))
			if len(values) != 3 || values[0] != name || values[1] != domain {
				t.Fatalf("unexpected sandbox variables: %q", values)
			}
			ip = values[2]
			addr, err := netip.ParseAddr(ip)
			if err != nil || !addr.IsLoopback() || addresses[ip] {
				t.Fatalf("expected distinct loopback address for %s, got %q", domain, ip)
			}
			addresses[ip] = true
			resolved, err := net.LookupHost(domain)
			if err != nil || len(resolved) != 1 || resolved[0] != ip {
				t.Fatalf("host lookup for %s returned %v (%v), want %s", domain, resolved, err, ip)
			}
			host = net.JoinHostPort(domain, port)
			t.Logf("%s resolves to %s", domain, ip)
		}
		server := command("exec", name, "python3", "-c", echoServer, name, guestPort)
		server.Stderr = os.Stderr
		if err := server.Start(); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = server.Process.Kill(); _ = server.Wait() })
		endpoints[host] = name
	}
	// Check both identities after both bindings have been established.
	for host, name := range endpoints {
		for attempt := 0; ; attempt++ {
			resp, err := client.Get("http://" + host)
			if err == nil {
				body, _ := io.ReadAll(resp.Body)
				resp.Body.Close()
				if string(body) != name {
					t.Fatalf("wrong sandbox at %s: %q", host, body)
				}
				break
			}
			if attempt >= 60 {
				t.Fatal(err)
			}
			time.Sleep(250 * time.Millisecond)
		}
		ws, _, err := (&websocket.Dialer{HandshakeTimeout: 3 * time.Second}).Dial("ws://"+host, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer ws.Close()
		ws.SetReadDeadline(time.Now().Add(3 * time.Second))
		_, msg, err := ws.ReadMessage()
		if err != nil || !strings.EqualFold(string(msg), "reload:"+name) {
			t.Fatalf("reload: %s %v", msg, err)
		}
	}
}

const echoServer = `
from http.server import BaseHTTPRequestHandler,ThreadingHTTPServer
import sys,base64,hashlib
class Handler(BaseHTTPRequestHandler):
    protocol_version="HTTP/1.1"
    def do_GET(self):
        name=sys.argv[1].encode()
        if "Sec-WebSocket-Key" in self.headers:
            key=self.headers["Sec-WebSocket-Key"]+"258EAFA5-E914-47DA-95CA-C5AB0DC85B11"
            self.send_response(101)
            self.send_header("Upgrade","websocket")
            self.send_header("Connection","Upgrade")
            self.send_header("Sec-WebSocket-Accept",base64.b64encode(hashlib.sha1(key.encode()).digest()).decode())
            self.end_headers()
            payload=b"reload:"+name
            self.wfile.write(bytes([129,len(payload)])+payload)
        else:
            self.send_response(200)
            self.send_header("Content-Length",str(len(name)))
            self.end_headers()
            self.wfile.write(name)
ThreadingHTTPServer(("0.0.0.0",int(sys.argv[2])),Handler).serve_forever()
`
