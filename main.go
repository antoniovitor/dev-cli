package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/term"
)

func interactive() bool {
	return term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd()))
}
func printJSON(v any) error { return json.NewEncoder(os.Stdout).Encode(v) }

func main() {
	root := &cobra.Command{Use: "dev", Short: "Open the sandbox for this project", SilenceUsage: true, SilenceErrors: true}
	root.CompletionOptions.DisableDefaultCmd = true
	root.RunE = dispatch
	root.Flags().String("name", "", "Select a sandbox")
	for _, def := range []struct{ use, summary string }{
		{"config", "Edit this project’s sandbox defaults with the creation form"},
		{"edit", "Edit the domain and published ports of a project sandbox"}, {"new", "Create another project sandbox"}, {"list", "List project sandboxes"}, {"stop", "Stop a project sandbox"}, {"rm", "Remove a project sandbox with confirmation"},
		{"exec -- COMMAND", "Execute in a project sandbox"}, {"publish PORT...", "Publish ports on the registered address"}, {"unpublish PORT...", "Remove port bindings"},
		{"sbx COMMAND", "Forward Docker Sandboxes commands"}, {"domains [list|status|adopt|sync] [NAME]", "Browse or manage registrations"},
		{"service ACTION", "Start, stop, restart or inspect DNS"}, {"setup", "Install local DNS integration"}, {"teardown", "Remove DNS integration"}, {"doctor", "Check networking and registrations"},
	} {
		c := &cobra.Command{Use: def.use, Short: def.summary, RunE: dispatch}
		switch c.Name() {
		case "config":
			c.Args = cobra.NoArgs
		case "sbx":
			c.DisableFlagParsing = true
		case "teardown":
			c.Flags().Bool("purge", false, "Delete local registry after confirmation")
		case "list", "domains", "doctor":
			c.Flags().Bool("json", false, "Print JSON")
			if c.Name() == "doctor" {
				c.Flags().Bool("dns-only", false, "Check only the DNS service and routing")
			}
		case "service", "setup":
		default:
			c.Flags().String("name", "", "Select a sandbox")
		}
		root.AddCommand(c)
	}
	if err := root.Execute(); err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			if err != exit {
				fmt.Fprintln(os.Stderr, err)
			}
			if exit.ExitCode() > 0 {
				os.Exit(exit.ExitCode())
			}
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func dispatch(c *cobra.Command, args []string) error {
	action := c.Name()
	name, _ := c.Flags().GetString("name")
	machine, _ := c.Flags().GetBool("json")
	if action == "sbx" && passthrough(args) {
		return native(args...).Run()
	}
	if action == "list" {
		boxes, err := inventory()
		if err != nil {
			return err
		}
		boxes, err = ProjectSandboxes(boxes)
		if err != nil {
			return err
		}
		if machine {
			return printJSON(boxes)
		}
		for _, b := range boxes {
			fmt.Printf("%s\t%s\t%s\n", b.Name, b.Agent, b.Status)
		}
		return nil
	}
	cfg, err := configuration()
	if err != nil {
		return err
	}
	switch action {
	case "config":
		return editProjectConfig(cfg)
	case "setup", "teardown", "service":
		purge, _ := c.Flags().GetBool("purge")
		return service(cfg, action, args, purge)
	case "doctor":
		dnsOnly, _ := c.Flags().GetBool("dns-only")
		return doctor(cfg, machine, dnsOnly)
	}
	db, err := OpenRegistry(cfg.path, cfg.Domains.Network, cfg.Domains.Suffix)
	if err != nil {
		return err
	}
	defer db.Close()
	app := &App{cfg: cfg, db: db, requireDNS: ensureDNS}
	switch action {
	case "domains":
		return app.domains(args, machine)
	case "sbx":
		return app.RunSandbox(args)
	}
	if action == "exec" && len(args) == 0 {
		return errors.New("usage: dev exec -- COMMAND")
	}
	if action != "exec" && !strings.HasSuffix(action, "publish") && len(args) > 0 {
		return c.Help()
	}
	return app.project(action, name, args)
}

type App struct {
	cfg        Config
	db         *Registry
	requireDNS func(Config) error
}
