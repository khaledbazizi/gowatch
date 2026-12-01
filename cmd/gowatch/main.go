package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/khaledbazizi/gowatch/internal/agent"
	"github.com/khaledbazizi/gowatch/internal/collect"
	"github.com/khaledbazizi/gowatch/internal/server"
)

// version is set at build time: go build -ldflags "-X main.version=v0.2.0"
var version = "dev"

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	switch os.Args[1] {
	case "agent":
		runAgent(os.Args[2:])
	case "server":
		runServer(os.Args[2:])
	case "version":
		fmt.Println(version)
	default:
		usage()
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, `usage:
  gowatch agent --once
  gowatch agent --server http://HOST:8080 [--interval 10s]
  gowatch server [--addr :8080]
  gowatch version

The token is read from the GOWATCH_TOKEN environment variable.`)
	os.Exit(2)
}

func runAgent(args []string) {
	fs := flag.NewFlagSet("agent", flag.ExitOnError)
	once := fs.Bool("once", false, "collect once, print JSON and exit")
	url := fs.String("server", "", "server URL, e.g. http://10.0.0.1:8080")
	interval := fs.Duration("interval", 10*time.Second, "time between reports")
	_ = fs.Parse(args)
	checksFile := fs.String("checks", "", "expectations file, e.g. gowatch.conf")
	var specs []check.Spec
	if *checksFile != "" {
		var err error
		if specs, err = loadSpecs(*checksFile); err != nil {
			fail(err)
		}
	}
	s.Checks = check.Run(context.Background(), check.ExecRunner, s.Init, specs)
	agent.Run(ctx, *url, token, *interval, specs)

	if *once {
		s, err := collect.Snapshot()
		if err != nil {
			fail(err)
		}
		out, _ := json.MarshalIndent(s, "", "  ")
		fmt.Println(string(out))
		return
	}

	token := os.Getenv("GOWATCH_TOKEN")
	if *url == "" || token == "" {
		fail(fmt.Errorf("--server and GOWATCH_TOKEN are required"))
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := agent.Run(ctx, *url, token, *interval); err != nil {
		fail(err)
	}
}

func runServer(args []string) {
	fs := flag.NewFlagSet("server", flag.ExitOnError)
	addr := fs.String("addr", ":8080", "address to listen on")
	downAfter := fs.Duration("down-after", 30*time.Second, "mark a host down after this long without a report")
	_ = fs.Parse(args)

	token := os.Getenv("GOWATCH_TOKEN")
	if token == "" {
		fail(fmt.Errorf("GOWATCH_TOKEN is required"))
	}
	if err := server.Run(*addr, token, *downAfter); err != nil {
		fail(err)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}
func loadSpecs(path string) ([]check.Spec, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	specs, err := check.ParseSpecs(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return specs, nil
}
