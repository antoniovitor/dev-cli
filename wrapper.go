package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

func (r Registration) env() map[string]string {
	return map[string]string{"DEV_SANDBOX_NAME": r.Name, "DEV_SANDBOX_DOMAIN": r.Domain, "DEV_SANDBOX_IP": r.IP}
}
func (r Registration) flags() []string {
	var args []string
	for k, v := range r.env() {
		args = append(args, "--env", k+"="+v)
	}
	return args
}

type entry struct {
	Registration
	active        bool
	owner         int
	project, file string
	kits          []string
}

func (db *Registry) entries() ([]entry, error) {
	rows, err := db.Query("SELECT name,domain,ip,active,owner,project,envfile,COALESCE(kits,'null') FROM registrations LEFT JOIN sandbox_kits USING(name) ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var all []entry
	for rows.Next() {
		var e entry
		var kits string
		if err = rows.Scan(&e.Name, &e.Domain, &e.IP, &e.active, &e.owner, &e.project, &e.file, &kits); err != nil {
			return nil, err
		}
		if err = json.Unmarshal([]byte(kits), &e.kits); err != nil {
			return nil, err
		}
		all = append(all, e)
	}
	return all, rows.Err()
}

func (a *App) sync() error {
	entries, err := a.db.entries()
	if err != nil {
		return err
	}
	boxes, err := inventory()
	if err != nil {
		return err
	}
	for _, e := range entries {
		if !e.active && syscall.Kill(e.owner, 0) != syscall.ESRCH {
			continue
		}
		if _, found := find(boxes, e.Name); !found {
			_, err = a.db.Exec("DELETE FROM registrations WHERE name=? AND owner=? AND active=?", e.Name, e.owner, e.active)
		} else if !e.active {
			err = a.db.Activate(e.Registration)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// RunSandbox handles local lifecycle commands while preserving the sbx terminal.
func (a *App) RunSandbox(args []string) error {
	if passthrough(args) {
		return native(args...).Run()
	}
	switch args[0] {
	case "rm", "remove", "delete", "prune":
		if err := native(args...).Run(); err != nil {
			return err
		}
		return a.sync()
	case "port":
		return a.changePorts(args[1], args[2], args[3:])
	case "exec":
		for i := 1; i < len(args); i++ {
			if args[i] == "--" {
				break
			}
			if strings.HasPrefix(args[i], "-") {
				if !strings.Contains(args[i], "=") && (args[i] == "-e" || args[i] == "--env" || args[i] == "--env-file" || args[i] == "-w" || args[i] == "--workdir" || args[i] == "-u" || args[i] == "--user") {
					i++
				}
				continue
			}
			r, err := a.db.Lookup(args[i])
			if errors.Is(err, sql.ErrNoRows) {
				break
			}
			if err != nil {
				return err
			}
			return native(append(append([]string{"exec"}, r.flags()...), args[1:]...)...).Run()
		}
		return native(args...).Run()
	}
	l, err := ParseLaunch(args)
	if err != nil {
		return err
	}
	return a.launch(l, nil)
}

func (a *App) changePorts(verb, name string, specs []string) error {
	r, err := a.db.Lookup(name)
	if err != nil {
		return fmt.Errorf("run dev domains adopt %s: %w", name, err)
	}
	if len(specs) == 0 {
		return errors.New("specify at least one port")
	}
	args := []string{"port", verb, name}
	for _, spec := range specs {
		if spec == "--json" || strings.HasPrefix(spec, "--format=") {
			args = append(args, spec)
			continue
		}
		p, err := ParsePort(spec, r.IP)
		if err != nil {
			return err
		}
		args = append(args, p.String())
	}
	if verb == "publish" {
		if err = a.requireDNS(a.cfg); err != nil {
			return err
		}
	}
	if err = native(args...).Run(); err != nil {
		return fmt.Errorf("%s failed, check bindings with sbx port ls %s: %w", verb, name, err)
	}
	return nil
}

func (a *App) launch(l launch, env *environment) error {
	if err := a.requireDNS(a.cfg); err != nil {
		return err
	}
	if err := a.sync(); err != nil {
		return err
	}
	boxes, err := inventory()
	if err != nil {
		return err
	}
	if err = l.identify(boxes...); err != nil {
		return err
	}
	_, exists := find(boxes, l.name)
	r, err := a.db.Lookup(l.name)
	if exists {
		if l.verb == "create" {
			return fmt.Errorf("sandbox %s already exists", l.name)
		}
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("unmanaged sandbox, run dev domains adopt %s", l.name)
		}
		if err != nil {
			return err
		}
		if l.alias != "" && !strings.EqualFold(l.alias+"."+a.db.suffix, r.Domain) {
			return fmt.Errorf("%s already owns %s", l.name, r.Domain)
		}
		if len(l.ports) > 0 {
			if err = a.changePorts("publish", l.name, l.ports); err != nil {
				return err
			}
		}
	} else {
		if !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("registration for %s is not available, run dev domains sync", l.name)
		}
		r, err = a.db.Reserve(l.name, l.alias)
		if err != nil {
			return err
		}
	}
	prepared := false
	defer func() {
		if !exists && !prepared {
			_ = a.db.Release(r)
		}
	}()
	if !exists {
		kits := l.kits
		if env != nil {
			kits = env.kits
		}
		data, err := json.Marshal(append([]string{}, kits...))
		if err != nil {
			return err
		}
		if _, err = a.db.Exec("INSERT INTO sandbox_kits(name,kits) VALUES(?,?)", r.Name, string(data)); err != nil {
			return err
		}
	}
	var cmd *exec.Cmd
	if env != nil {
		cmd, err = a.envCommand(env, r, exists)
		if err != nil {
			return err
		}
	} else {
		args := append([]string{l.verb, "--name", r.Name}, l.flags...)
		args = append(args, r.flags()...)
		if !exists {
			for _, spec := range l.ports {
				p, err := ParsePort(spec, r.IP)
				if err != nil {
					return err
				}
				if err = p.check(); err != nil {
					return err
				}
				args = append(args, "--publish", p.String())
			}
		}
		args = append(args, l.positionals...)
		args = append(args, l.tail...)
		cmd = native(args...)
		customKitBuilder(cmd, l.kits)
	}
	if exists {
		return cmd.Run()
	}
	if err = cmd.Start(); err != nil {
		return err
	}
	prepared = true
	return a.awaitCreation(cmd, r)
}

// A foreground agent may remain attached for hours. Observe creation while
// Docker retains the terminal, and check the final state even on a nonzero exit.
func (a *App) awaitCreation(cmd *exec.Cmd, r Registration) error {
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	ticker := time.NewTicker(350 * time.Millisecond)
	defer ticker.Stop()
	var childErr, activationErr error
	active, finished := false, false
	for !finished {
		select {
		case childErr = <-done:
			finished = true
		case <-ticker.C:
		}
		boxes, err := inventory()
		if err != nil {
			if finished {
				return fmt.Errorf("cannot verify %s, run dev domains sync: %w", r.Name, err)
			}
			continue
		}
		if _, ok := find(boxes, r.Name); ok {
			if !active {
				activationErr = a.db.Activate(r)
				if activationErr != nil {
					fmt.Fprintln(os.Stderr, "registration failed, run dev domains sync:", activationErr)
				}
				active = true
			}
			if !finished {
				ticker.Stop()
			}
		} else if finished {
			if err = a.db.Release(r); err != nil {
				return err
			}
		}
	}
	return errors.Join(childErr, activationErr)
}

func (a *App) adopt(name string) error {
	boxes, err := inventory()
	if err != nil {
		return err
	}
	if _, ok := find(boxes, name); !ok {
		return fmt.Errorf("unknown sandbox %s", name)
	}
	if err = a.requireDNS(a.cfg); err != nil {
		return err
	}
	r, err := a.db.Reserve(name, "")
	if err != nil {
		return err
	}
	if err = a.db.Activate(r); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "Registered %s at %s. Existing bindings on other addresses need migration.\n", r.Domain, r.IP)
	return native("port", "ls", name).Run()
}

func (a *App) project(action, name string, args []string) error {
	dir, err := projectRoot()
	if err != nil {
		return err
	}
	boxes, err := inventory()
	if err != nil {
		return err
	}
	matches := localBoxes(boxes, dir)
	entries, err := a.db.entries()
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.project == dir {
			if _, ok := find(matches, e.Name); !ok {
				if b, ok := find(boxes, e.Name); ok {
					matches = append(matches, b)
				}
			}
		}
	}
	if action == "new" || action == "dev" && len(matches) == 0 && name == "" {
		return a.create(dir, name, boxes, action == "new")
	}
	if name == "" {
		switch len(matches) {
		case 0:
			return errors.New("no project sandbox, run dev new")
		case 1:
			name = matches[0].Name
		default:
			name, err = choose(matches, entries, action == "dev")
			if err != nil {
				return err
			}
			if name == "" {
				return a.create(dir, "", boxes, true)
			}
		}
	}
	if _, ok := find(matches, name); !ok {
		return fmt.Errorf("%s is not a sandbox for %s", name, dir)
	}
	switch action {
	case "stop":
		return native("stop", name).Run()
	case "rm":
		return a.RunSandbox([]string{"rm", name})
	}
	if _, err = a.db.Lookup(name); errors.Is(err, sql.ErrNoRows) {
		if !confirm("Adopt " + name + " for local DNS?") {
			if action == "dev" {
				return native("run", "--name", name).Run()
			}
			return fmt.Errorf("run dev domains adopt %s", name)
		}
		if err = a.adopt(name); err != nil {
			return err
		}
	} else if err != nil {
		return err
	}
	switch action {
	case "edit":
		for _, e := range entries {
			if e.Name == name {
				return a.edit(name, e.file != "")
			}
		}
		return a.edit(name, false)
	case "exec":
		return a.RunSandbox(append([]string{"exec", name}, args...))
	case "publish", "unpublish":
		return a.changePorts(action, name, args)
	}
	var env *environment
	for _, e := range entries {
		if e.Name == name && e.file != "" {
			env, err = readEnvironment(filepath.Dir(e.file), e.file)
			if err != nil {
				return err
			}
		}
	}
	return a.launch(launch{verb: "run", name: name}, env)
}
