package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func projectRoot() (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	cwd, err = filepath.EvalSymlinks(cwd)
	if err != nil {
		return "", err
	}
	for dir := cwd; ; dir = filepath.Dir(dir) {
		for _, file := range []string{"sbxenv.yaml", ".git"} {
			if _, err := os.Stat(filepath.Join(dir, file)); err == nil {
				return dir, nil
			} else if !os.IsNotExist(err) {
				return "", err
			}
		}
		if dir == filepath.Dir(dir) {
			return cwd, nil
		}
	}
}

type Sandbox struct {
	Name      string `json:"name"`
	Agent     string `json:"agent"`
	Status    string `json:"status"`
	Workspace string `json:"workspace"`
}

func output(command string, args ...string) ([]byte, error) {
	cmd := exec.Command(command, args...)
	data, err := cmd.Output()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return nil, fmt.Errorf("%s: %w: %s", command, err, strings.TrimSpace(string(exit.Stderr)))
	}
	return data, err
}

func native(args ...string) *exec.Cmd {
	cmd := exec.Command("sbx", args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd
}

// Never interpret a malformed or incomplete listing as an empty inventory.
func records(data []byte, key string) ([]map[string]any, error) {
	data = bytes.TrimSpace(data)
	if len(data) > 0 && data[0] == '{' {
		var envelope map[string]json.RawMessage
		if err := json.Unmarshal(data, &envelope); err != nil {
			return nil, err
		}
		data = envelope[key]
	}
	var rows []map[string]any
	if err := json.Unmarshal(data, &rows); err != nil || rows == nil {
		return nil, fmt.Errorf("unexpected sbx %s JSON", key)
	}
	return rows, nil
}

func field(row map[string]any, keys ...string) string {
	for _, key := range keys {
		for k, v := range row {
			if strings.EqualFold(k, key) && v != nil {
				switch value := v.(type) {
				case string:
					return value
				case float64:
					return fmt.Sprint(value)
				case map[string]any:
					return field(value, "hostPath", "host_path", "path", "source", "name")
				case []any:
					if len(value) > 0 {
						return field(map[string]any{"item": value[0]}, "item")
					}
				}
			}
		}
	}
	return ""
}

func inventory() ([]Sandbox, error) {
	data, err := output("sbx", "ls", "--json")
	if err != nil {
		return nil, err
	}
	return ReadInventory(data)
}

func ReadInventory(data []byte) ([]Sandbox, error) {
	rows, err := records(data, "sandboxes")
	if err != nil {
		return nil, err
	}
	boxes := []Sandbox{}
	for _, r := range rows {
		b := Sandbox{field(r, "name"), field(r, "agent"), field(r, "status", "state"), field(r, "workspace", "workspaces", "workspace_path", "workspacePath", "workspace_dir")}
		if b.Name == "" {
			return nil, errors.New("sbx returned a sandbox without a name")
		}
		boxes = append(boxes, b)
	}
	return boxes, nil
}

func localBoxes(boxes []Sandbox, dir string) []Sandbox {
	matches := []Sandbox{}
	for _, b := range boxes {
		if b.Workspace == "" {
			continue
		}
		path, err := filepath.EvalSymlinks(b.Workspace)
		if err == nil && path == dir {
			matches = append(matches, b)
		}
	}
	return matches
}

func find(boxes []Sandbox, name string) (Sandbox, bool) {
	for _, box := range boxes {
		if box.Name == name {
			return box, true
		}
	}
	return Sandbox{}, false
}

// ProjectSandboxes matches primary host workspaces, including stopped sessions.
func ProjectSandboxes(boxes []Sandbox) ([]Sandbox, error) {
	dir, err := projectRoot()
	if err != nil {
		return nil, err
	}
	return localBoxes(boxes, dir), nil
}
