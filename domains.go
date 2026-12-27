package main

import (
	"errors"
	"fmt"
	"net"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type Domain struct {
	Registration
	Status string   `json:"status"`
	Ports  []string `json:"ports"`
}

func (a *App) registrations() ([]Domain, error) {
	entries, err := a.db.entries()
	if err != nil {
		return nil, err
	}
	boxes, err := inventory()
	if err != nil {
		return nil, err
	}
	result := []Domain{}
	for _, e := range entries {
		if !e.active {
			continue
		}
		d := Domain{e.Registration, "missing", []string{}}
		if b, ok := find(boxes, e.Name); ok {
			d.Status = b.Status
			rows, err := portRows(e.Name)
			if err != nil {
				return nil, err
			}
			for _, p := range rows {
				ip, port := hostBinding(p)
				if ip == e.IP && port != "" && port != "0" && !slices.Contains(d.Ports, port) {
					d.Ports = append(d.Ports, port)
				}
			}
		}
		result = append(result, d)
	}
	return result, nil
}

func (a *App) domains(args []string, machine bool) error {
	if len(args) == 1 && args[0] == "sync" {
		return a.sync()
	}
	if len(args) == 2 && args[0] == "adopt" {
		return a.adopt(args[1])
	}
	if len(args) == 0 && interactive() && !machine {
		_, err := browse(nil, a)
		return err
	}
	data, err := a.registrations()
	if err != nil {
		return err
	}
	if len(args) == 2 && args[0] == "status" {
		idx := slices.IndexFunc(data, func(d Domain) bool { return d.Name == args[1] })
		if idx < 0 {
			return errors.New("registration not found")
		}
		if machine {
			return printJSON(data[idx])
		}
		data = data[idx : idx+1]
	} else if len(args) > 0 && (len(args) != 1 || args[0] != "list") {
		return errors.New("usage: dev domains [list|status NAME|adopt NAME|sync]")
	}
	if machine {
		return printJSON(data)
	}
	for _, d := range data {
		fmt.Printf("%s\t%s\t%s\t%s\t%s\n", d.Name, d.Domain, d.IP, strings.Join(d.Ports, ","), d.Status)
	}
	return nil
}

type item struct{ title, description, value string }

func (i item) Title() string       { return i.title }
func (i item) Description() string { return i.description }
func (i item) FilterValue() string { return i.title + " " + i.description }

func sandboxItem(b Sandbox, e entry) item {
	title := b.Name
	for _, detail := range []string{b.Agent, b.Status} {
		if detail != "" {
			title += " · " + detail
		}
	}
	location := "Unmanaged"
	if e.active {
		location = e.Domain + " · " + e.IP
		if b.Kits == nil {
			b.Kits = e.kits
		}
	}
	kits := strings.Join(b.Kits, ", ")
	if b.Kits == nil {
		kits = "unknown"
	} else if len(b.Kits) == 0 {
		kits = "none"
	}
	return item{title, "Kits: " + kits + "\n" + location, b.Name}
}

func choose(boxes []Sandbox, entries []entry, allowNew bool) (string, error) {
	if !interactive() {
		return "", errors.New("multiple sandboxes, specify --name")
	}
	byName := map[string]entry{}
	for _, e := range entries {
		byName[e.Name] = e
	}
	var items []list.Item
	for _, b := range boxes {
		e := byName[b.Name]
		if b.Kits == nil && e.kits == nil && e.file != "" {
			if env, err := readEnvironment(filepath.Dir(e.file), e.file); err == nil {
				e.kits = env.kits
			}
		}
		items = append(items, sandboxItem(b, e))
	}
	if allowNew {
		items = append(items, item{title: "+ Create new sandbox"})
	}
	return browse(items, nil)
}

func (a *App) domainItems() ([]list.Item, error) {
	data, err := a.registrations()
	if err != nil {
		return nil, err
	}
	var items []list.Item
	for _, d := range data {
		ports := d.Ports
		if len(ports) == 0 {
			ports = []string{""}
		}
		for _, p := range ports {
			addr, url := d.Domain, ""
			if p != "" {
				addr += ":" + p
				url = "http://" + addr
			}
			items = append(items, item{addr, d.Name + " · " + d.IP + " · " + d.Status, url})
		}
	}
	return items, nil
}

type picker struct {
	list     list.Model
	app      *App
	selected *item
	message  string
}

func browse(items []list.Item, a *App) (string, error) {
	if a != nil {
		var err error
		items, err = a.domainItems()
		if err != nil {
			return "", err
		}
	}
	delegate := list.NewDefaultDelegate()
	if a == nil {
		delegate.SetHeight(3)
	}
	l := list.New(items, delegate, 78, 20)
	l.Title = "Select a sandbox"
	l.SetShowHelp(false)
	if a != nil {
		l.Title = "Sandbox domains"
	}
	result, err := tea.NewProgram(&picker{list: l, app: a}, tea.WithAltScreen()).Run()
	if err != nil {
		return "", err
	}
	selected := result.(*picker).selected
	if selected == nil && a == nil {
		return "", errors.New("selection cancelled")
	}
	if selected == nil {
		return "", nil
	}
	return selected.value, nil
}
func (m *picker) Init() tea.Cmd { return nil }
func (m *picker) View() string {
	keys := "↑↓ move   / filter   enter select   esc cancel"
	if m.app != nil {
		keys = "↑↓ move   / filter   enter open   c copy   r refresh   q quit"
	}
	return m.list.View() + "\n" + lipgloss.NewStyle().Foreground(lipgloss.Color("12")).Render(keys) + "\n" + m.message
}
func (m *picker) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch event := msg.(type) {
	case tea.WindowSizeMsg:
		m.list.SetSize(event.Width, max(4, event.Height-3))
	case tea.KeyMsg:
		if m.list.FilterState() != list.Filtering {
			switch event.String() {
			case "q", "esc", "ctrl+c":
				return m, tea.Quit
			case "r":
				if m.app != nil {
					items, err := m.app.domainItems()
					if err != nil {
						m.message = err.Error()
						return m, nil
					}
					m.message = ""
					return m, m.list.SetItems(items)
				}
			case "enter", "c":
				i, ok := m.list.SelectedItem().(item)
				if !ok {
					return m, nil
				}
				if m.app == nil {
					if event.String() == "enter" {
						m.selected = &i
						return m, tea.Quit
					}
					return m, nil
				}
				if i.value == "" {
					m.message = "No published HTTP port"
					return m, nil
				}
				cmd := exec.Command("xdg-open", i.value)
				m.message = "Opened " + i.value
				if event.String() == "c" {
					cmd = exec.Command("wl-copy")
					cmd.Stdin = strings.NewReader(i.value)
					m.message = "Copied " + i.value
				}
				if err := cmd.Run(); err != nil {
					m.message = err.Error()
				}
				return m, nil
			}
		}
	}
	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func doctor(cfg Config, machine, dnsOnly bool) error {
	checks := map[string]bool{}
	checks["DNS service"] = dnsReady(cfg)
	routes, e := output("resolvectl", "domain", "dev-dns0")
	checks["DNS routing"] = e == nil && slices.Contains(strings.Fields(string(routes)), "~"+cfg.Domains.Suffix)
	if dnsOnly {
		return reportChecks(checks, machine, "DNS service", "DNS routing")
	}
	_, err := exec.LookPath("sbx")
	checks["sbx"] = err == nil
	boxes, err := inventory()
	checks["sandbox daemon"] = err == nil
	db, e := OpenRegistry(cfg.path, cfg.Domains.Network, cfg.Domains.Suffix)
	checks["database"] = e == nil
	checks["registrations"] = false
	if e == nil {
		defer db.Close()
		entries, e := db.entries()
		valid := err == nil && e == nil
		for _, entry := range entries {
			if _, ok := find(boxes, entry.Name); !ok || !entry.active {
				valid = false
			}
		}
		checks["registrations"] = valid
		ln, e := net.Listen("tcp4", db.pool.Addr().Next().String()+":0")
		checks["loopback"] = e == nil
		if e == nil {
			ln.Close()
		}
	}
	return reportChecks(checks, machine, "sbx", "sandbox daemon", "DNS service", "DNS routing", "loopback", "database", "registrations")
}

func reportChecks(checks map[string]bool, machine bool, names ...string) error {
	failed := false
	for _, k := range names {
		verdict := "ok"
		if !checks[k] {
			verdict = "failed"
			failed = true
		}
		if !machine {
			fmt.Printf("%-20s %s\n", k, verdict)
		}
	}
	if machine {
		if err := printJSON(checks); err != nil {
			return err
		}
	}
	if failed {
		return errors.New("diagnostics found problems")
	}
	return nil
}
