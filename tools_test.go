package main

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
)

func TestOpenCodeKit(t *testing.T) {
	const ref = "sbx/opencode-mixin:latest"
	count := 0
	for _, option := range choices(mixins, []string{ref}, "Other kits…") {
		if option.Value == ref {
			count++
			if option.Key != "OpenCode CLI" {
				t.Errorf("unexpected kit label %q", option.Key)
			}
		}
	}
	if count != 1 {
		t.Errorf("got %d OpenCode options", count)
	}
}

func TestCreationHistory(t *testing.T) {
	host, ports := "shop", "3000"
	fields := []huh.Field{
		huh.NewInput().Key("Hostname").Value(&host),
		huh.NewInput().Key("Ports").Value(&ports),
	}
	layout := creationLayout{huh.LayoutDefault, answer("Agent", "codex") + answer("Kits", ""), fields}
	form := huh.NewForm(huh.NewGroup(fields[0]), huh.NewGroup(fields[1])).WithLayout(layout)
	form.Init()
	if view := form.View(); !strings.Contains(view, "codex") || !strings.Contains(view, "none") || strings.Contains(view, "3000") {
		t.Fatal(view)
	}
	form.NextField()
	form.NextGroup()
	if view := form.View(); !strings.Contains(view, "shop") || !strings.Contains(view, "Hostname") {
		t.Fatal(view)
	}
	form.PrevGroup()
	form.Update(tea.KeyMsg{Type: tea.KeyCtrlU})
	form.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("store")})
	form.NextField()
	form.NextGroup()
	if view := form.View(); !strings.Contains(view, "store") || strings.Contains(view, "shop") {
		t.Fatal(view)
	}
}

func TestConflictingCredentialKits(t *testing.T) {
	const codex = "sbx/codex-mixin:latest"
	const opencode = "sbx/opencode-mixin:latest"
	for _, kits := range [][]string{{codex, opencode}, {"docker.io/" + opencode, codex}} {
		if err := (kitPaths{}).validate("shell", kits); err == nil || !strings.Contains(err.Error(), "credential") {
			t.Errorf("expected credential conflict for %v, got %v", kits, err)
		}
	}
	for _, kits := range [][]string{{codex}, {opencode}, {codex, "org/opencode-mixin:latest"}, {opencode, "sbx/codex-mixin:v1"}} {
		if err := (kitPaths{}).validate("shell", kits); err != nil {
			t.Errorf("%v: %v", kits, err)
		}
	}
}
