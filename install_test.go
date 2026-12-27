package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestInstallSyncsBeforeDoctor(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("installer refuses root")
	}
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	script, err := os.ReadFile("install.sh")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "bin"), 0700); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{
		"install.sh": string(script),
		"sbx":        "#!/bin/sh\nexit 1",
		"resolvectl": "#!/bin/sh\nexit 1",
		"bin/dev": `#!/bin/sh
case "$*" in
  "--help"|"doctor --dns-only") exit 0 ;;
  "domains sync") touch "$HOME/synced" ;;
  doctor) test -f "$HOME/synced" || { echo "registrations failed"; exit 1; }
    touch "$HOME/checked" ;;
  *) exit 2 ;;
esac
`,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0700); err != nil {
			t.Fatal(err)
		}
	}
	if out, err := exec.Command(filepath.Join(dir, "install.sh")).CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(dir, "checked")); err != nil {
		t.Fatal("installer skipped doctor", err)
	}
}
