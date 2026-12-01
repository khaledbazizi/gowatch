package check

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"time"

	"github.com/khaledbazizi/gowatch/internal/collect"
)

// Spec is one line of the expectations file.
type Spec struct {
	Kind string // only "service" for now
	Arg  string
}

// ParseSpecs reads the file: one expectation per line, '#' starts a comment.
func ParseSpecs(r io.Reader) ([]Spec, error) {
	var specs []Spec
	sc := bufio.NewScanner(r)
	for n := 1; sc.Scan(); n++ {
		line, _, _ := strings.Cut(sc.Text(), "#")
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		if len(fields) != 2 || fields[0] != "service" {
			return nil, fmt.Errorf("line %d: expected \"service NAME\"", n)
		}
		if !validName(fields[1]) {
			return nil, fmt.Errorf("line %d: invalid service name %q", n, fields[1])
		}
		specs = append(specs, Spec{Kind: fields[0], Arg: fields[1]})
	}
	return specs, sc.Err()
}

// validName keeps odd characters (and a leading '-') out of command arguments.
func validName(s string) bool {
	if s == "" || s[0] == '-' {
		return false
	}
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
		case r == '.', r == '_', r == '-', r == '@':
		default:
			return false
		}
	}
	return true
}

// Runner runs a command and returns its combined output. It returns an error
// only when the command could not run at all, because a stopped service makes
// these tools exit non-zero and that is an answer, not a failure.
type Runner func(ctx context.Context, name string, args ...string) (string, error)

// ExecRunner is the real Runner. There is no shell, so arguments can't inject.
func ExecRunner(ctx context.Context, name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	out, err := exec.CommandContext(ctx, name, args...).CombinedOutput()
	if ctx.Err() != nil {
		return "", fmt.Errorf("%s: %w", name, ctx.Err())
	}
	var exitErr *exec.ExitError
	if err != nil && !errors.As(err, &exitErr) {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func commandFor(initName, svc string) (string, []string, error) {
	switch initName {
	case "systemd":
		return "systemctl", []string{"show", "--property=LoadState", "--property=ActiveState", svc}, nil
	case "openrc":
		return "rc-service", []string{svc, "status"}, nil
	case "runit":
		return "sv", []string{"status", svc}, nil
	}
	return "", nil, fmt.Errorf("unsupported init system %q", initName)
}

func parse(initName, out string) (string, bool) {
	switch initName {
	case "systemd":
		return parseSystemd(out)
	case "openrc":
		return parseOpenRC(out)
	case "runit":
		return parseRunit(out)
	}
	return "unknown", false
}

func parseSystemd(out string) (string, bool) {
	props := map[string]string{}
	for _, line := range strings.Split(out, "\n") {
		if k, v, ok := strings.Cut(line, "="); ok {
			props[k] = v
		}
	}
	if props["LoadState"] == "not-found" {
		return "not found", false
	}
	st := props["ActiveState"]
	if st == "" {
		return "unknown", false
	}
	return st, st == "active"
}

func parseOpenRC(out string) (string, bool) {
	if strings.Contains(out, "does not exist") {
		return "not found", false
	}
	_, after, ok := strings.Cut(out, "status:")
	if !ok {
		return "unknown", false
	}
	f := strings.Fields(after)
	if len(f) == 0 {
		return "unknown", false
	}
	return f[0], f[0] == "started"
}

func parseRunit(out string) (string, bool) {
	state, _, ok := strings.Cut(out, ":")
	if !ok {
		return "unknown", false
	}
	state = strings.TrimSpace(state)
	return state, state == "run"
}

// Run evaluates every spec, in order.
func Run(ctx context.Context, run Runner, initName string, specs []Spec) []collect.Check {
	results := make([]collect.Check, 0, len(specs))
	for _, sp := range specs {
		c := collect.Check{Name: sp.Kind + " " + sp.Arg}
		name, args, err := commandFor(initName, sp.Arg)
		if err == nil {
			var out string
			if out, err = run(ctx, name, args...); err == nil {
				c.Detail, c.OK = parse(initName, out)
			}
		}
		if err != nil {
			c.Detail = "error: " + err.Error()
		}
		results = append(results, c)
	}
	return results
}
