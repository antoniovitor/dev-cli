package main

import (
	"reflect"
	"testing"
)

func TestSandboxOptionsStopAtAgentArguments(t *testing.T) {
	req, err := ParseLaunch([]string{"run", "--name=store", "-p3000", "--domain", "shop", "codex", ".", "--", "-p", "literal", "--name", "agent"})
	if err != nil || req.name != "store" || req.alias != "shop" || !reflect.DeepEqual(req.ports, []string{"3000"}) || !reflect.DeepEqual(req.tail, []string{"--", "-p", "literal", "--name", "agent"}) {
		t.Fatal(req, err)
	}
}

func TestCompactEnvironmentAndMemoryFlags(t *testing.T) {
	req, err := ParseLaunch([]string{"run", "-eMODE=dev", "-m2g", "codex", "."})
	if err != nil || !reflect.DeepEqual(req.positionals, []string{"codex", "."}) {
		t.Fatal(req, err)
	}
}

func TestDefaultNameUsesWorkspace(t *testing.T) {
	req, err := ParseLaunch([]string{"run", "codex", "/tmp/My Project"})
	if err != nil {
		t.Fatal(err)
	}
	if err = req.identify(); err != nil || req.name != "codex-my-project" {
		t.Fatal(req, err)
	}
}
