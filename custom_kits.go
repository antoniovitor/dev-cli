package main

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"

	"github.com/charmbracelet/huh"
)

//go:embed config/kits/*
var customKits embed.FS

type kitPaths struct {
	codex, openCode string
}

func sharedKits() (kitPaths, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return kitPaths{}, err
	}
	root := filepath.Join(dir, "dev", "kits")
	return kitPaths{filepath.Join(root, "codex-yolo"), filepath.Join(root, "opencode-yolo")}, nil
}

func (p kitPaths) options() []huh.Option[string] {
	return append(slices.Clone(mixins),
		huh.NewOption("Custom Codex CLI (YOLO, no approvals or inner sandbox)", p.codex),
		huh.NewOption("Custom OpenCode CLI (YOLO, auto-approve)", p.openCode))
}

// Install only missing directories. A user's kit may differ from the bundled version.
func prepareCustomKits(kits []string) error {
	paths, err := sharedKits()
	if err != nil {
		return err
	}
	for _, dest := range []string{paths.codex, paths.openCode} {
		if !slices.Contains(kits, dest) {
			continue
		}
		if info, err := os.Stat(dest); err == nil && info.IsDir() {
			continue
		} else if err != nil && !os.IsNotExist(err) {
			return err
		}
		src, err := fs.Sub(customKits, "config/kits/"+filepath.Base(dest))
		if err != nil {
			return err
		}
		if err := os.CopyFS(dest, src); err != nil {
			return fmt.Errorf("install custom kit %s: %w", dest, err)
		}
	}
	return nil
}

func customKitBuilder(cmd *exec.Cmd, kits []string) {
	if _, set := os.LookupEnv("SBX_KIT_BUILDER"); set {
		return
	}
	paths, err := sharedKits()
	if err == nil && (slices.Contains(kits, paths.codex) || slices.Contains(kits, paths.openCode)) {
		cmd.Env = append(cmd.Environ(), "SBX_KIT_BUILDER=sandbox")
	}
}
