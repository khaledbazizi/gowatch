package check

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name, initName, out, wantState string
		wantOK                         bool
	}{
		{"systemd active", "systemd", "LoadState=loaded\nActiveState=active", "active", true},
		{"systemd failed", "systemd", "LoadState=loaded\nActiveState=failed", "failed", false},
		{"systemd missing", "systemd", "LoadState=not-found\nActiveState=inactive", "not found", false},
		{"openrc started", "openrc", " * status: started", "started", true},
		{"openrc stopped", "openrc", " * status: stopped", "stopped", false},
		{"openrc crashed", "openrc", " * status: crashed", "crashed", false},
		{"openrc missing", "openrc", "rc-service: service `nginx' does not exist", "not found", false},
		{"runit run", "runit", "run: nginx: (pid 123) 45s", "run", true},
		{"runit down", "runit", "down: nginx: 3s, normally up", "down", false},
		{"garbage", "openrc", "???", "unknown", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			state, ok := parse(tc.initName, tc.out)
			if state != tc.wantState || ok != tc.wantOK {
				t.Fatalf("got (%q, %v), want (%q, %v)", state, ok, tc.wantState, tc.wantOK)
			}
		})
	}
}

func TestParseSpecs(t *testing.T) {
	good := "# comment\nservice nginx  # trailing\n\nservice ssh\n"
	specs, err := ParseSpecs(strings.NewReader(good))
	if err != nil {
		t.Fatal(err)
	}
	if len(specs) != 2 || specs[0].Arg != "nginx" || specs[1].Arg != "ssh" {
		t.Fatalf("unexpected specs: %+v", specs)
	}
	for _, bad := range []string{"service", "port 80", "service a b", "service -rf", "service a;b"} {
		if _, err := ParseSpecs(strings.NewReader(bad)); err == nil {
			t.Errorf("expected an error for %q", bad)
		}
	}
}

func TestRun(t *testing.T) {
	fake := func(ctx context.Context, name string, args ...string) (string, error) {
		switch args[len(args)-1] {
		case "up":
			return "LoadState=loaded\nActiveState=active", nil
		case "bad":
			return "LoadState=loaded\nActiveState=failed", nil
		}
		return "", errors.New("could not run")
	}
	specs := []Spec{{"service", "up"}, {"service", "bad"}, {"service", "boom"}}
	got := Run(context.Background(), fake, "systemd", specs)
	if len(got) != 3 || !got[0].OK || got[1].OK || got[2].OK {
		t.Fatalf("unexpected results: %+v", got)
	}
	if !strings.HasPrefix(got[2].Detail, "error:") {
		t.Fatalf("detail should start with error:, got %q", got[2].Detail)
	}
}

func TestRunUnsupportedInit(t *testing.T) {
	got := Run(context.Background(), nil, "unknown", []Spec{{"service", "x"}})
	if len(got) != 1 || got[0].OK || !strings.HasPrefix(got[0].Detail, "error:") {
		t.Fatalf("unexpected results: %+v", got)
	}
}
