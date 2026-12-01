package collect

import (
	"os"
	"path/filepath"
)

func DetectInit(root string) string {
	isDir := func(p string) bool {
		fi, err := os.Stat(filepath.Join(root, p))
		return err == nil && fi.IsDir()
	}
	switch {
	case isDir("run/systemd/system"): // the check sd_booted(3) documents
		return "systemd"
	case isDir("run/openrc"):
		return "openrc"
	case isDir("run/runit") || isDir("etc/runit"): // my guess, untested
		return "runit"
	default:
		return "unknown"
	}
}
