package collect

import (
	"os"
	"path/filepath"
	"testing"
)

func writeTemp(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "f")
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestReadUptime(t *testing.T) {
	got, err := readUptime(writeTemp(t, "12345.67 54321.00\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got != 12345.67 {
		t.Fatalf("got %v, want 12345.67", got)
	}
}

func TestReadLoad(t *testing.T) {
	got, err := readLoad(writeTemp(t, "0.52 0.40 0.31 1/234 5678\n"))
	if err != nil {
		t.Fatal(err)
	}
	want := Load{One: 0.52, Five: 0.40, Fifteen: 0.31}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestReadMemory(t *testing.T) {
	p := writeTemp(t, "MemTotal:       16384000 kB\nMemFree:         1000 kB\nMemAvailable:    8192000 kB\n")
	got, err := readMemory(p)
	if err != nil {
		t.Fatal(err)
	}
	if got.TotalKB != 16384000 || got.AvailableKB != 8192000 || got.UsedPct != 50 {
		t.Fatalf("unexpected result: %+v", got)
	}
}

func TestReadMemoryMissingField(t *testing.T) {
	if _, err := readMemory(writeTemp(t, "MemTotal: 100 kB\n")); err == nil {
		t.Fatal("expected an error when MemAvailable is missing")
	}
}

func TestReadOSName(t *testing.T) {
	p := writeTemp(t, "NAME=\"Alpine Linux\"\nPRETTY_NAME=\"Alpine Linux v3.24\"\n")
	got, err := readOSName(p)
	if err != nil {
		t.Fatal(err)
	}
	if got != "Alpine Linux v3.24" {
		t.Fatalf("got %q", got)
	}
}

func TestReadDisk(t *testing.T) {
	got, err := readDisk(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if got.TotalBytes == 0 || got.UsedPct < 0 || got.UsedPct > 100 {
		t.Fatalf("unexpected result: %+v", got)
	}
}
func TestDetectInit(t *testing.T) {
	tests := []struct{ dir, want string }{
		{"run/systemd/system", "systemd"},
		{"run/openrc", "openrc"},
		{"etc/runit", "runit"},
		{"", "unknown"},
	}
	for _, tc := range tests {
		root := t.TempDir()
		if tc.dir != "" {
			if err := os.MkdirAll(filepath.Join(root, tc.dir), 0o755); err != nil {
				t.Fatal(err)
			}
		}
		if got := DetectInit(root); got != tc.want {
			t.Errorf("dir %q: got %q, want %q", tc.dir, got, tc.want)
		}
	}
}
