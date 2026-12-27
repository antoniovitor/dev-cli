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

const (
	codexMixin    = "sbx/codex-mixin:latest"
	openCodeMixin = "sbx/opencode-mixin:latest"
)

var mixins = []huh.Option[string]{
	huh.NewOption("GitHub CLI", "sbx/github-cli:latest"),
	huh.NewOption("Playwright", "sbx/playwright:latest"),
	huh.NewOption("Git SSH signing", "sbx/git-ssh-sign:latest"),
	huh.NewOption("Codex CLI", codexMixin),
	huh.NewOption("Claude Code CLI", "sbx/claude-mixin:latest"),
	huh.NewOption("Docker Agent CLI", "sbx/docker-agent-mixin:latest"),
	huh.NewOption("OpenCode CLI", openCodeMixin),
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
	paths, err := sharedKits()
	if err != nil {
		return "", nil, err
	}
	options = choices(paths.options(), defaults, "Other kits…")
	validate := func(kits []string) error { return paths.validate(agent, kits) }
	history := answer("Agent", agent)
	if err := questionnaire(history, huh.NewMultiSelect[string]().Title("Additional kits (optional)").
		Description("Space toggles a kit. Enter continues with the selected kits.").
		Options(options...).Validate(validate).Value(&kits)); err != nil {
		return "", nil, err
	}
	if slices.Contains(kits, "") {
		kits = slices.DeleteFunc(kits, func(ref string) bool { return ref == "" })
		var custom string
		history += answer("Kits", strings.Join(kits, ", "))
		if err := questionnaire(history, huh.NewInput().Title("Kit references, comma separated").Placeholder("./local-kit, org/kit:tag").
			Validate(func(value string) error {
				return validate(append(slices.Clip(kits), splitList(value)...))
			}).Value(&custom)); err != nil {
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

func (p kitPaths) validate(agent string, kits []string) error {
	if slices.Contains(kits, p.codex) && (agent == "codex" || agent == "opencode") ||
		slices.Contains(kits, p.openCode) && agent == "opencode" {
		return errors.New("use Shell as the agent for these custom kits to avoid duplicating the agent or its credentials")
	}
	var codex, openCode bool
	for _, kit := range kits {
		switch strings.TrimPrefix(kit, "docker.io/") {
		case codexMixin:
			codex = true
		case openCodeMixin:
			openCode = true
		}
	}
	if codex && slices.Contains(kits, p.codex) || openCode && slices.Contains(kits, p.openCode) {
		return errors.New("select only one version of each CLI")
	}
	if openCode && slices.Contains(kits, p.codex) {
		return errors.New("choose Custom OpenCode CLI with Custom Codex CLI to avoid duplicate OpenAI credentials")
	}
	if codex && openCode {
		return errors.New("choose either Codex CLI or OpenCode CLI: both claim the same sandbox credential")
	}
	return nil
}
