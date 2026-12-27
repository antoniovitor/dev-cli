package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/charmbracelet/huh"
	"gopkg.in/yaml.v3"
)

type projectAnswers struct {
	agent, name, ports, workspace, extra, vars string
	kits                                       []string
}

func projectDefaults(dir string, cfg Config, data []byte) (projectAnswers, error) {
	d := document{}
	if len(bytes.TrimSpace(data)) == 0 {
		d.Agent, d.Kits = cfg.Sandbox.Agent, cfg.Sandbox.Kits
		for _, port := range cfg.Sandbox.Ports {
			d.Ports = append(d.Ports, Port{Sandbox: port})
		}
	} else {
		decoder := yaml.NewDecoder(bytes.NewReader(data))
		if err := decoder.Decode(&d); err != nil && err != io.EOF {
			return projectAnswers{}, err
		}
		if err := decoder.Decode(new(yaml.Node)); err != io.EOF {
			return projectAnswers{}, errors.New("expected a single YAML document")
		}
	}
	if d.Name == "" {
		d.Name = nextName(dir, nil)
	}
	if d.Agent == "" {
		d.Agent = cfg.Sandbox.Agent
	}
	if d.Workspace == "" {
		d.Workspace = "."
	}
	var ports, extra, vars []string
	for _, p := range d.Ports {
		spec := strconv.Itoa(p.Sandbox)
		if p.Host != 0 && p.Host != p.Sandbox {
			spec = strconv.Itoa(p.Host) + ":" + spec
		}
		if p.Protocol != "" {
			spec += "/" + p.Protocol
		}
		ports = append(ports, spec)
	}
	for _, mount := range d.Extra {
		extra = append(extra, mount["path"])
	}
	for key, value := range d.Env {
		vars = append(vars, key+"="+value)
	}
	slices.Sort(vars)
	return projectAnswers{agent: d.Agent, name: d.Name, kits: d.Kits, workspace: d.Workspace,
		ports: strings.Join(ports, ", "), extra: strings.Join(extra, ", "), vars: strings.Join(vars, ", ")}, nil
}

func editProjectConfig(cfg Config) error {
	if !interactive() {
		return errors.New("dev config needs a terminal")
	}
	dir, err := projectRoot()
	if err != nil {
		return err
	}
	path := filepath.Join(dir, "sbxenv.yaml")
	data, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	before, err := projectDefaults(dir, cfg, data)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	after := before
	after.agent, after.kits, err = chooseTools(before.agent, before.kits)
	if err != nil {
		return err
	}
	history, err := promptName(after.agent, after.kits, &after.name, nil)
	if err != nil {
		return err
	}
	fields := workspaceFields(&after.ports, &after.workspace, &after.extra, &after.vars)
	save := true
	fields = append(fields, huh.NewConfirm().Title("Save project defaults including these variables?").Description(path).Value(&save))
	if err = questionnaire(history, fields...); err != nil || !save {
		return err
	}
	updated, err := updateProjectConfig(data, before, after)
	if err != nil {
		return err
	}
	if err := prepareCustomKits(after.kits); err != nil {
		return err
	}
	if bytes.Equal(data, updated) {
		return nil
	}
	if err := saveProjectConfig(path, data, updated); err != nil {
		return err
	}
	fmt.Println("Saved", path)
	return nil
}

func saveProjectConfig(path string, data, updated []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".sbxenv-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err = tmp.Write(updated); err != nil {
		tmp.Close()
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	if data == nil {
		return os.Link(tmp.Name(), path)
	}
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%s is not a regular file", path)
	}
	current, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if !bytes.Equal(data, current) {
		return errors.New("sbxenv.yaml changed, reopen dev config")
	}
	if err = os.Chmod(tmp.Name(), info.Mode().Perm()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// Patch only fields the user changed. Docker supports more settings than the form.
func updateProjectConfig(data []byte, before, after projectAnswers) ([]byte, error) {
	var root yaml.Node
	if err := yaml.Unmarshal(data, &root); err != nil {
		return nil, err
	}
	mapping := &yaml.Node{Kind: yaml.MappingNode}
	if len(root.Content) > 0 {
		mapping = root.Content[0]
		if mapping.Kind != yaml.MappingNode {
			return nil, errors.New("expected a YAML mapping in sbxenv.yaml")
		}
	}
	fresh := len(root.Content) == 0
	changes := map[string]any{}
	if fresh {
		changes["schemaVersion"] = "1"
	}
	if fresh || before.name != after.name {
		changes["name"] = after.name
	}
	if fresh || before.agent != after.agent {
		changes["agent"] = after.agent
	}
	if fresh || before.workspace != after.workspace {
		changes["workspace"] = after.workspace
	}
	// Huh returns selections in menu order. Keep the original kit order.
	var kits []string
	for _, ref := range before.kits {
		if slices.Contains(after.kits, ref) {
			kits = append(kits, ref)
		}
	}
	for _, ref := range after.kits {
		if !slices.Contains(before.kits, ref) {
			kits = append(kits, ref)
		}
	}
	if fresh && len(kits) > 0 || !slices.Equal(before.kits, kits) {
		changes["kits"] = kits
	}
	if before.ports != after.ports || fresh && after.ports != "" {
		ports, err := parsePorts(after.ports)
		if err != nil {
			return nil, err
		}
		changes["ports"] = ports
	}
	if before.extra != after.extra {
		var old document
		if err := mapping.Decode(&old); err != nil {
			return nil, err
		}
		var mounts []map[string]string
		for _, path := range splitList(after.extra) {
			mount := map[string]string{"path": path}
			for _, m := range old.Extra {
				if m["path"] == path {
					mount = m
					break
				}
			}
			mounts = append(mounts, mount)
		}
		changes["additionalWorkspaces"] = mounts
	}
	if before.vars != after.vars {
		env, err := parseVariables(after.vars)
		if err != nil {
			return nil, err
		}
		changes["env"] = env
	}
	if len(changes) == 0 {
		return data, nil
	}
	for _, key := range []string{"schemaVersion", "name", "agent", "workspace", "kits", "ports", "additionalWorkspaces", "env"} {
		value, ok := changes[key]
		if !ok {
			continue
		}
		var node yaml.Node
		if err := node.Encode(value); err != nil {
			return nil, err
		}
		i := 0
		for i < len(mapping.Content) && mapping.Content[i].Value != key {
			i += 2
		}
		if i == len(mapping.Content) {
			mapping.Content = append(mapping.Content, &yaml.Node{Kind: yaml.ScalarNode, Value: key}, &node)
		} else {
			mapping.Content[i+1] = &node
		}
	}
	return yaml.Marshal(mapping)
}
