package main

import (
	"errors"
	"slices"
	"strings"

	"github.com/charmbracelet/huh"
)

// The empty value opens custom input. Keep the catalog local so creation
// doesn't depend on registry access or downloading a kit to discover it.
var agents = []huh.Option[string]{
	huh.NewOption("Codex", "codex"),
	huh.NewOption("Claude Code", "claude"),
	huh.NewOption("GitHub Copilot", "copilot"),
	huh.NewOption("Cursor", "cursor"),
	huh.NewOption("Devin", "devin"),
	huh.NewOption("Docker Agent", "docker-agent"),
	huh.NewOption("Droid", "droid"),
	huh.NewOption("Kiro", "kiro"),
	huh.NewOption("OpenCode", "opencode"),
	huh.NewOption("Shell", "shell"),
}

var mixins = []huh.Option[string]{
	huh.NewOption("GitHub CLI", "sbx/github-cli:latest"),
	huh.NewOption("Playwright", "sbx/playwright:latest"),
	huh.NewOption("Git SSH signing", "sbx/git-ssh-sign:latest"),
	huh.NewOption("Codex CLI", "sbx/codex-mixin:latest"),
	huh.NewOption("Claude Code CLI", "sbx/claude-mixin:latest"),
	huh.NewOption("Docker Agent CLI", "sbx/docker-agent-mixin:latest"),
	huh.NewOption("OpenCode CLI", "sbx/opencode-mixin:latest"),
	huh.NewOption("Pi CLI", "sbx/pi-mixin:latest"),
}

func choices(catalog []huh.Option[string], defaults []string, custom string) []huh.Option[string] {
	options := slices.Clone(catalog)
	for _, ref := range defaults {
		if ref != "" && !slices.ContainsFunc(options, func(opt huh.Option[string]) bool { return opt.Value == ref }) {
			options = append(options, huh.NewOption(ref, ref))
		}
	}
	return append(options, huh.NewOption(custom, ""))
}

func chooseTools(agent string, defaults []string) (string, []string, error) {
	options := choices(agents, []string{agent}, "Other agent or workload kit…")
	if err := huh.NewSelect[string]().Title("Agent").Options(options...).Value(&agent).Run(); err != nil {
		return "", nil, err
	}
	if agent == "" {
		err := huh.NewInput().Title("Agent name or workload kit reference").Validate(func(value string) error {
			if v := strings.TrimSpace(value); v == "" || strings.HasPrefix(v, "-") {
				return errors.New("enter an agent name or a kit reference")
			}
			return nil
		}).Value(&agent).Run()
		if err != nil {
			return "", nil, err
		}
		agent = strings.TrimSpace(agent)
	}
	kits := slices.Clone(defaults)
	options = choices(mixins, defaults, "Other kits…")
	history := answer("Agent", agent)
	if err := questionnaire(history, huh.NewMultiSelect[string]().Title("Additional kits (optional)").
		Description("Space toggles a kit. Enter continues with the selected kits.").
		Options(options...).Value(&kits)); err != nil {
		return "", nil, err
	}
	if slices.Contains(kits, "") {
		kits = slices.DeleteFunc(kits, func(ref string) bool { return ref == "" })
		var custom string
		history += answer("Kits", strings.Join(kits, ", "))
		if err := questionnaire(history, huh.NewInput().Title("Kit references, comma separated").Placeholder("./local-kit, org/kit:tag").Value(&custom)); err != nil {
			return "", nil, err
		}
		for _, ref := range splitList(custom) {
			if !slices.Contains(kits, ref) {
				kits = append(kits, ref)
			}
		}
	}
	return agent, kits, nil
}
