package main

import (
	"errors"
	"fmt"
	"strings"

	"github.com/charmbracelet/huh"
)

func (db *Registry) validateAlias(alias string) error {
	if !hostname(strings.ToLower(alias) + "." + db.suffix) {
		return fmt.Errorf("enter a valid hostname before .%s", db.suffix)
	}
	return nil
}

func (db *Registry) changeDomain(r Registration, alias string) error {
	if err := db.validateAlias(alias); err != nil {
		return err
	}
	domain := strings.ToLower(alias) + "." + db.suffix
	result, err := db.Exec("UPDATE registrations SET domain=? WHERE name=? AND domain=? AND ip=? AND active=1", domain, r.Name, r.Domain, r.IP)
	if err != nil {
		return fmt.Errorf("cannot assign %s: %w", domain, err)
	}
	if n, err := result.RowsAffected(); err != nil || n != 1 {
		return errors.New("registration changed, reopen dev edit")
	}
	return nil
}

func parsePorts(value string) ([]Port, error) {
	var ports []Port
	for _, spec := range splitList(value) {
		p, err := ParsePort(spec, "")
		if err != nil {
			return nil, fmt.Errorf("invalid port %q: %w", spec, err)
		}
		ports = append(ports, p)
	}
	return ports, nil
}

func portRows(name string) ([]map[string]any, error) {
	data, err := output("sbx", "port", "ls", name, "--json")
	if err != nil {
		return nil, err
	}
	return records(data, "ports")
}

func hostBinding(row map[string]any) (string, string) {
	return field(row, "hostIP", "host_ip", "hostAddress", "host_address", "address"), field(row, "hostPort", "host_port", "host")
}

func managedBindings(rows []map[string]any, ip string) []string {
	var specs []string
	for _, row := range rows {
		address, host := hostBinding(row)
		if address != ip {
			continue
		}
		sandbox := field(row, "sandboxPort", "sandbox_port", "sandbox", "containerPort", "container_port", "targetPort", "target_port", "port")
		spec := host + ":" + sandbox
		if protocol := field(row, "protocol", "proto"); protocol != "" {
			spec += "/" + protocol
		}
		if _, err := ParsePort(spec, ip); err == nil {
			specs = append(specs, spec)
		}
	}
	return specs
}

func (a *App) edit(name string, fromFile bool) error {
	if !interactive() {
		return errors.New("dev edit needs a terminal")
	}
	for {
		r, err := a.db.Lookup(name)
		if err != nil {
			return err
		}
		rows, portErr := portRows(name)
		specs := managedBindings(rows, r.IP)
		ports := strings.Join(specs, ", ")
		if ports == "" {
			ports = "none"
		}
		if portErr != nil {
			ports = "unavailable"
		} else if len(rows) > len(specs) {
			ports += " (other bindings hidden)"
		}
		description := fmt.Sprintf("%s · %s\nTCP ports on this IP: %s", r.Domain, r.IP, ports)
		if fromFile {
			description += "\nPort edits are live. The next environment plan may restore YAML settings."
		}
		options := []huh.Option[string]{huh.NewOption("Add ports", "publish")}
		if len(specs) > 0 {
			options = append(options, huh.NewOption("Remove ports", "unpublish"))
		}
		options = append(options, huh.NewOption("Change domain", "domain"), huh.NewOption("Done", "done"))
		var action string
		if err = huh.NewSelect[string]().Title("Edit " + name).Description(description).Options(options...).Value(&action).Run(); err != nil {
			return err
		}
		switch action {
		case "done":
			return nil
		case "domain":
			alias := strings.TrimSuffix(r.Domain, "."+a.db.suffix)
			if err = huh.NewInput().Title("Hostname before ." + a.db.suffix).Value(&alias).Validate(a.db.validateAlias).Run(); err != nil {
				return err
			}
			if err = a.db.changeDomain(r, alias); err != nil {
				return err
			}
		case "publish":
			var input string
			if err = huh.NewInput().Title("Ports to add").Placeholder("3000, 8080:4000").Value(&input).Validate(func(v string) error { _, err := parsePorts(v); return err }).Run(); err != nil {
				return err
			}
			if add := splitList(input); len(add) > 0 {
				if err = a.changePorts(action, name, add); err != nil {
					return err
				}
			}
		case "unpublish":
			var remove []string
			if err = huh.NewMultiSelect[string]().Title("Ports to remove").Description("Space toggles a mapping. Enter removes selected mappings.").Options(huh.NewOptions(specs...)...).Value(&remove).Run(); err != nil {
				return err
			}
			if len(remove) > 0 {
				if err = a.changePorts(action, name, remove); err != nil {
					return err
				}
			}
		}
	}
}
