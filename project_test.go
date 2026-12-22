package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestProjectDiscovery(t *testing.T) {
	root := t.TempDir()
	project := filepath.Join(root, "store")
	for _, d := range []string{filepath.Join(root, ".git"), filepath.Join(project, "src")} {
		if err := os.MkdirAll(d, 0700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(project, "sbxenv.yaml"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "checkout")
	if err := os.Symlink(project, link); err != nil {
		t.Fatal(err)
	}
	t.Chdir(filepath.Join(link, "src"))
	matches, err := ProjectSandboxes([]Sandbox{
		{Name: "first", Workspace: project, Status: "running"},
		{Name: "second", Workspace: link, Status: "stopped"},
		{Name: "unrelated", Workspace: root},
	})
	if err != nil || len(matches) != 2 || matches[0].Name != "first" || matches[1].Name != "second" {
		t.Fatal(matches, err)
	}
}
