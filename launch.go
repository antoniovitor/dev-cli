package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

type launch struct {
	verb, name, alias               string
	ports, flags, positionals, tail []string
}

func passthrough(args []string) bool {
	if len(args) == 0 {
		return true
	}
	for _, s := range args {
		if s == "--" {
			break
		}
		if s == "--cloud" || s == "-h" || s == "--help" {
			return true
		}
	}
	switch args[0] {
	case "run", "create", "exec", "rm", "remove", "delete", "prune":
		return false
	case "port":
		return len(args) < 3 || (args[1] != "publish" && args[1] != "unpublish")
	}
	return true
}

func ParseLaunch(args []string) (launch, error) {
	l := launch{verb: args[0]}
	args = args[1:]
	for len(args) > 0 {
		arg := args[0]
		if arg == "--" {
			l.tail = args
			break
		}
		args = args[1:]
		if !strings.HasPrefix(arg, "-") {
			l.positionals = append(l.positionals, arg)
			continue
		}
		key, value, has := strings.Cut(arg, "=")
		if strings.HasPrefix(arg, "-p") && len(arg) > 2 && !has {
			key, value, has = "-p", arg[2:], true
		}
		if !has && len(arg) > 2 && arg[0] == '-' && strings.ContainsRune("emtwv", rune(arg[1])) {
			l.flags = append(l.flags, arg)
			continue
		}
		if !has && !slices.Contains([]string{"--clone", "--detach", "-d", "--no-progress", "--rm", "--no-input", "--debug", "-D", "--new"}, key) {
			if len(args) == 0 {
				return l, fmt.Errorf("%s requires a value", key)
			}
			value, args = args[0], args[1:]
		}
		switch key {
		case "--name":
			l.name = value
		case "--domain":
			l.alias = value
		case "--publish", "-p":
			l.ports = append(l.ports, value)
		default:
			l.flags = append(l.flags, arg)
			if !has && value != "" {
				l.flags = append(l.flags, value)
			}
		}
	}
	return l, nil
}

var invalidName = regexp.MustCompile("[^a-z0-9-]+")

func defaultName(agent, dir string) string {
	s := strings.Trim(invalidName.ReplaceAllString(strings.ToLower(filepath.Base(agent)+"-"+filepath.Base(dir)), "-"), "-")
	if len(s) > 63 {
		s = strings.TrimRight(s[:63], "-")
	}
	return s
}
func (l *launch) identify() error {
	if l.name != "" {
		return nil
	}
	if len(l.positionals) == 0 {
		return errors.New("provide an agent or --name")
	}
	dir, err := os.Getwd()
	if err != nil {
		return err
	}
	if len(l.positionals) > 1 {
		dir, err = filepath.Abs(strings.Split(l.positionals[1], ":")[0])
		if err != nil {
			return err
		}
	}
	l.name = defaultName(l.positionals[0], dir)
	return nil
}
