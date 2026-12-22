package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/charmbracelet/huh"
	"gopkg.in/yaml.v3"
)

type document struct {
	Version   string              `yaml:"schemaVersion"`
	Name      string              `yaml:"name,omitempty"`
	Agent     string              `yaml:"agent,omitempty"`
	Kits      []string            `yaml:"kits,omitempty"`
	Workspace string              `yaml:"workspace,omitempty"`
	Extra     []map[string]string `yaml:"additionalWorkspaces,omitempty"`
	Ports     []Port              `yaml:"ports,omitempty"`
	Env       map[string]string   `yaml:"env,omitempty"`
}

func (d document) launchOptions() launch {
	l := launch{verb: "run", name: d.Name, positionals: []string{d.Agent, d.Workspace}}
	for _, kit := range d.Kits {
		l.flags = append(l.flags, "--kit", kit)
	}
	for _, extra := range d.Extra {
		l.positionals = append(l.positionals, extra["path"])
	}
	for key, value := range d.Env {
		l.flags = append(l.flags, "--env", key+"="+value)
	}
	return l
}

type environment struct {
	dir, file, name, agent string
	paths                  []string
	ports                  []Port
}

func readEnvironment(dir, file string) (*environment, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	e := &environment{dir: dir, file: file}
	for _, path := range []string{filepath.Join(home, ".sbxenv.yaml"), file} {
		data, err := os.ReadFile(path)
		if os.IsNotExist(err) && path != file {
			continue
		}
		if err != nil {
			return nil, err
		}
		var d struct {
			Agent string `yaml:"agent"`
			Name  string `yaml:"name"`
			Ports []Port `yaml:"ports"`
		}
		if err = yaml.Unmarshal(data, &d); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		if d.Name != "" {
			e.name = d.Name
		}
		if d.Agent != "" {
			e.agent = d.Agent
		}
		e.paths = append(e.paths, path)
		e.ports = append(e.ports, d.Ports...)
	}
	if e.name == "" {
		e.name = defaultName(e.agent, dir)
	}
	return e, nil
}

func (e *environment) Overlay(r Registration) ([]byte, error) {
	override := document{Version: "1", Env: r.env()}
	indexes := map[string]int{}
	for _, raw := range e.ports {
		p, err := raw.bind(r.IP)
		if err != nil {
			return nil, err
		}
		if p.Protocol == "" {
			p.Protocol = "tcp4"
		}
		key := fmt.Sprintf("%d/%s", p.Sandbox, p.Protocol)
		if i, ok := indexes[key]; ok {
			override.Ports[i] = p
		} else {
			indexes[key] = len(override.Ports)
			override.Ports = append(override.Ports, p)
		}
	}
	return yaml.Marshal(override)
}

func (a *App) envCommand(e *environment, r Registration, exists bool) (*exec.Cmd, error) {
	data, err := e.Overlay(r)
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(filepath.Dir(a.cfg.path), "overrides")
	if err = os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, r.Name+".yaml")
	temp, err := os.CreateTemp(dir, "override-")
	if err != nil {
		return nil, err
	}
	defer os.Remove(temp.Name())
	if _, err = temp.Write(data); err != nil {
		temp.Close()
		return nil, err
	}
	if err = temp.Close(); err != nil {
		return nil, err
	}
	if err = os.Rename(temp.Name(), path); err != nil {
		return nil, err
	}
	args := append([]string{"env", "run", "--name", r.Name}, e.paths...)
	args = append(args, path)
	if exists {
		plan := native(append([]string{"env", "plan"}, args[2:]...)...)
		plan.Dir = e.dir
		if err = plan.Run(); err != nil {
			return nil, err
		}
	}
	// Docker owns approval of the plan. Never pass --force.
	if _, err = a.db.Exec("UPDATE registrations SET project=?,envfile=? WHERE name=?", e.dir, e.file, r.Name); err != nil {
		return nil, err
	}
	cmd := native(args...)
	cmd.Dir = e.dir
	return cmd, nil
}

func confirm(prompt string) bool {
	if !interactive() {
		return false
	}
	var yes bool
	return huh.NewConfirm().Title(prompt).Value(&yes).Run() == nil && yes
}
func splitList(s string) []string {
	var items []string
	for _, v := range strings.Split(s, ",") {
		if v = strings.TrimSpace(v); v != "" {
			items = append(items, v)
		}
	}
	return items
}

func (a *App) create(dir, name string, boxes []Sandbox, forceWizard bool) error {
	file := filepath.Join(dir, "sbxenv.yaml")
	_, err := os.Stat(file)
	hasFile := err == nil
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if hasFile && !forceWizard {
		e, err := readEnvironment(dir, file)
		if err != nil {
			return err
		}
		if _, exists := find(boxes, e.name); exists {
			return fmt.Errorf("%s already exists outside this project, use dev new", e.name)
		}
		return a.launch(launch{verb: "run", name: e.name}, e)
	}
	if !interactive() {
		return errors.New("creation wizard needs a terminal or a project sbxenv.yaml")
	}
	agent, kits, err := chooseTools(a.cfg.Sandbox.Agent, a.cfg.Sandbox.Kits)
	if err != nil {
		return err
	}
	if name == "" {
		base := defaultName(agent, dir)
		name = base
		for i := 2; ; i++ {
			if _, ok := find(boxes, name); !ok {
				break
			}
			name = fmt.Sprintf("%.56s-%d", base, i)
		}
	}
	if err = huh.NewInput().Title("Sandbox name").Value(&name).Run(); err != nil {
		return err
	}
	if _, ok := find(boxes, name); ok {
		return fmt.Errorf("%s already exists", name)
	}
	alias := strings.ToLower(name)
	ports := []string{}
	for _, p := range a.cfg.Sandbox.Ports {
		ports = append(ports, strconv.Itoa(p))
	}
	published, workspace, extra, vars := strings.Join(ports, ","), dir, "", ""
	save := a.cfg.Sandbox.Save && !hasFile
	fields := []huh.Field{
		huh.NewInput().Title("Hostname before ." + a.db.suffix).Value(&alias),
		huh.NewInput().Title("Ports (3000, 8080:4000)").Value(&published),
		huh.NewInput().Title("Workspace").Value(&workspace),
		huh.NewInput().Title("Additional workspace paths, comma separated").Value(&extra),
		huh.NewInput().Title("Non-secret variables (KEY=value, KEY=value)").Value(&vars),
	}
	if !hasFile {
		fields = append(fields, huh.NewConfirm().Title("Save sbxenv.yaml including these variables?").Value(&save))
	}
	if err = huh.NewForm(huh.NewGroup(fields...)).Run(); err != nil {
		return err
	}
	d := document{Version: "1", Name: name, Agent: agent, Kits: kits, Workspace: workspace, Env: map[string]string{}}
	specs := splitList(published)
	for _, s := range specs {
		p, err := ParsePort(s, "")
		if err != nil {
			return err
		}
		d.Ports = append(d.Ports, p)
	}
	for _, path := range splitList(extra) {
		d.Extra = append(d.Extra, map[string]string{"path": path})
	}
	for _, s := range splitList(vars) {
		key, value, ok := strings.Cut(s, "=")
		if !ok || key == "" || strings.HasPrefix(key, "DEV_SANDBOX_") {
			return fmt.Errorf("invalid or reserved variable %q", key)
		}
		d.Env[key] = value
	}
	if !save {
		l := d.launchOptions()
		l.alias, l.ports = alias, specs
		return a.launch(l, nil)
	}
	if workspace == dir {
		d.Workspace = "."
	}
	data, err := yaml.Marshal(d)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(file, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	if _, err = f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	e, err := readEnvironment(dir, file)
	if err != nil {
		return err
	}
	return a.launch(launch{verb: "run", name: name, alias: alias}, e)
}
