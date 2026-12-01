// Package collect reads machine statistics from /proc and the filesystem.
package collect

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// Stats is one snapshot of a machine.
type Stats struct {
	Hostname   string    `json:"hostname"`
	OS         string    `json:"os"`
	Kernel     string    `json:"kernel"`
	Time       time.Time `json:"time"`
	UptimeSecs float64   `json:"uptime_secs"`
	Load       Load      `json:"load"`
	Memory     Memory    `json:"memory"`
	Disk       Disk      `json:"disk"`
	Init   string  `json:"init"`
	Checks []Check `json:"checks,omitempty"`
}

type Load struct {
	One     float64 `json:"1m"`
	Five    float64 `json:"5m"`
	Fifteen float64 `json:"15m"`
}

type Memory struct {
	TotalKB     uint64  `json:"total_kb"`
	AvailableKB uint64  `json:"available_kb"`
	UsedPct     float64 `json:"used_pct"`
}

type Disk struct {
	Path       string  `json:"path"`
	TotalBytes uint64  `json:"total_bytes"`
	FreeBytes  uint64  `json:"free_bytes"`
	UsedPct    float64 `json:"used_pct"`
}

type Check struct {
	Name   string `json:"name"`
	OK     bool   `json:"ok"`
	Detail string `json:"detail"`
}

func Snapshot() (Stats, error) {
	var s Stats
	var err error

	if s.Hostname, err = os.Hostname(); err != nil {
		return s, fmt.Errorf("hostname: %w", err)
	}
	s.Time = time.Now().UTC()
	s.OS, _ = readOSName("/etc/os-release")
	s.Kernel, _ = readKernel("/proc/sys/kernel/osrelease")
	s.Init = DetectInit("/")

	if s.UptimeSecs, err = readUptime("/proc/uptime"); err != nil {
		return s, fmt.Errorf("uptime: %w", err)
	}
	if s.Load, err = readLoad("/proc/loadavg"); err != nil {
		return s, fmt.Errorf("load: %w", err)
	}
	if s.Memory, err = readMemory("/proc/meminfo"); err != nil {
		return s, fmt.Errorf("memory: %w", err)
	}
	if s.Disk, err = readDisk("/"); err != nil {
		return s, fmt.Errorf("disk: %w", err)
	}
	return s, nil
}

func round1(x float64) float64 { return math.Round(x*10) / 10 }

func readUptime(path string) (float64, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	fields := strings.Fields(string(b))
	if len(fields) < 1 {
		return 0, fmt.Errorf("unexpected format in %s", path)
	}
	return strconv.ParseFloat(fields[0], 64)
}

func readLoad(path string) (Load, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Load{}, err
	}
	fields := strings.Fields(string(b))
	if len(fields) < 3 {
		return Load{}, fmt.Errorf("unexpected format in %s", path)
	}
	var v [3]float64
	for i := range v {
		if v[i], err = strconv.ParseFloat(fields[i], 64); err != nil {
			return Load{}, err
		}
	}
	return Load{One: v[0], Five: v[1], Fifteen: v[2]}, nil
}

func readMemory(path string) (Memory, error) {
	f, err := os.Open(path)
	if err != nil {
		return Memory{}, err
	}
	defer f.Close()

	var total, avail uint64
	var haveTotal, haveAvail bool

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		key, rest, ok := strings.Cut(sc.Text(), ":")
		if !ok || (key != "MemTotal" && key != "MemAvailable") {
			continue
		}
		fields := strings.Fields(rest)
		if len(fields) < 1 {
			return Memory{}, fmt.Errorf("no value for %s in %s", key, path)
		}
		v, err := strconv.ParseUint(fields[0], 10, 64)
		if err != nil {
			return Memory{}, err
		}
		if key == "MemTotal" {
			total, haveTotal = v, true
		} else {
			avail, haveAvail = v, true
		}
	}
	if err := sc.Err(); err != nil {
		return Memory{}, err
	}
	if !haveTotal || !haveAvail || total == 0 {
		return Memory{}, fmt.Errorf("MemTotal or MemAvailable missing in %s", path)
	}
	if avail > total {
		avail = total
	}
	used := float64(total-avail) / float64(total) * 100
	return Memory{TotalKB: total, AvailableKB: avail, UsedPct: round1(used)}, nil
}

func readDisk(path string) (Disk, error) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil {
		return Disk{}, err
	}
	bsize := uint64(st.Bsize)
	blocks := uint64(st.Blocks)
	bfree := uint64(st.Bfree)
	bavail := uint64(st.Bavail)

	used := (blocks - bfree) * bsize
	avail := bavail * bsize
	pct := 0.0
	if used+avail > 0 {
		pct = float64(used) / float64(used+avail) * 100
	}
	return Disk{
		Path:       path,
		TotalBytes: blocks * bsize,
		FreeBytes:  avail,
		UsedPct:    round1(pct),
	}, nil
}

func readOSName(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		key, val, ok := strings.Cut(sc.Text(), "=")
		if ok && key == "PRETTY_NAME" {
			return strings.Trim(val, `"'`), nil
		}
	}
	if err := sc.Err(); err != nil {
		return "", err
	}
	return "", fmt.Errorf("PRETTY_NAME not found in %s", path)
}

func readKernel(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(b)), nil
}
