// Package server receives stats from agents and serves the dashboard.
package server

import (
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/khaledbazizi/gowatch/internal/collect"
)

type entry struct {
	stats collect.Stats
	seen  time.Time
}

type Server struct {
	token     string
	downAfter time.Duration

	mu    sync.RWMutex
	hosts map[string]entry
}

func New(token string, downAfter time.Duration) *Server {
	return &Server{token: token, downAfter: downAfter, hosts: map[string]entry{}}
}

// Run starts the HTTP server.
func Run(addr, token string, downAfter time.Duration) error {
	s := New(token, downAfter)
	fmt.Println("listening on", addr)
	return http.ListenAndServe(addr, s.Handler())
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/report", s.handleReport)
	mux.HandleFunc("/api/hosts", s.handleHosts)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "ok")
	})
	mux.HandleFunc("/", s.handlePage)
	return mux
}

func (s *Server) authorized(r *http.Request) bool {
	got := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	return subtle.ConstantTimeCompare([]byte(got), []byte(s.token)) == 1
}

func (s *Server) handleReport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}
	if !s.authorized(r) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	var st collect.Stats
	if err := json.NewDecoder(r.Body).Decode(&st); err != nil || st.Hostname == "" {
		http.Error(w, "bad report", http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	s.hosts[st.Hostname] = entry{stats: st, seen: time.Now()}
	s.mu.Unlock()
	w.WriteHeader(http.StatusNoContent)
}

type HostView struct {
	Hostname string   `json:"hostname"`
	OS       string   `json:"os"`
	Kernel   string   `json:"kernel"`
	Up       bool     `json:"up"`
	LastSeen string   `json:"last_seen"`
	Uptime   string   `json:"uptime"`
	Load1    float64  `json:"load_1m"`
	MemPct   float64  `json:"mem_used_pct"`
	DiskPct  float64  `json:"disk_used_pct"`
	_        struct{} `json:"-"`
	Init    string          `json:"init"`
	Status  string          `json:"status"` // ok, degraded or down
	Failing int             `json:"failing"`
	Checks  []collect.Check `json:"checks"`
}

func (s *Server) views() []HostView {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]HostView, 0, len(s.hosts))
	failing := 0
	for _, c := range e.stats.Checks {
		if !c.OK {
			failing++
		}
	}
	up := age < s.downAfter
	status := "ok"
	if !up {
		status = "down"
	} else if failing > 0 {
		status = "degraded"
	}
	for _, e := range s.hosts {
		age := time.Since(e.seen)
		out = append(out, HostView{
			Hostname: e.stats.Hostname,
			OS:       e.stats.OS,
			Kernel:   e.stats.Kernel,
			Up:       age < s.downAfter,
			LastSeen: age.Round(time.Second).String() + " ago",
			Uptime:   (time.Duration(e.stats.UptimeSecs) * time.Second).Round(time.Minute).String(),
			Load1:    e.stats.Load.One,
			MemPct:   e.stats.Memory.UsedPct,
			DiskPct:  e.stats.Disk.UsedPct,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Hostname < out[j].Hostname })
	return out
}

func (s *Server) handleHosts(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(s.views())
}

const page = `<!doctype html>
<html><head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>gowatch</title>
<style>
 body{font-family:system-ui,sans-serif;margin:2rem;background:#111;color:#eee}
 table{border-collapse:collapse;width:100%}
 th,td{text-align:left;padding:.5rem .8rem;border-bottom:1px solid #333}
 .up{color:#4ade80}.down{color:#f87171}
 #msg{color:#fbbf24;margin:.5rem 0;min-height:1.2em}
</style></head><body>
<h1>gowatch</h1>
<div id="msg"></div>
<table>
<thead><tr><th>Host</th><th>Status</th><th>OS</th><th>Uptime</th><th>Load</th><th>Memory</th><th>Disk</th><th>Last seen</th></tr></thead>
<tbody id="rows"></tbody>
</table>
<script>
async function refresh() {
  const msg = document.getElementById('msg');
  const tbody = document.getElementById('rows');
const bad = (h.checks || []).filter(c => !c.ok);
const total = (h.checks || []).length;
const checks = total === 0 ? '-' : bad.length === 0 ? 'all ' + total + ' ok'
  : bad.map(c => c.name.replace('service ', '') + ' (' + c.detail + ')').join(', ');
const cls = {ok: 'up', degraded: 'degraded', down: 'down'}[h.status];
// cells: [h.hostname, h.status, h.os, h.uptime, h.load_1m, h.mem_used_pct + '%',
//         h.disk_used_pct + '%', checks, h.last_seen]  and colour cell 1 with cls
  try {
    const r = await fetch('/api/hosts');
    if (!r.ok) throw new Error(r.status);
    const hosts = await r.json();
    tbody.replaceChildren();
    for (const h of hosts) {
      const tr = document.createElement('tr');
      const cells = [h.hostname, h.up ? 'up' : 'down', h.os, h.uptime,
                     h.load_1m, h.mem_used_pct + '%', h.disk_used_pct + '%', h.last_seen];
      cells.forEach((v, i) => {
        const td = document.createElement('td');
        td.textContent = v;
        if (i === 1) td.className = h.up ? 'up' : 'down';
        tr.appendChild(td);
      });
      tbody.appendChild(tr);
    }
    msg.textContent = hosts.length ? '' : 'No agents have reported yet.';
  } catch (e) {
    msg.textContent = 'Cannot reach the server, retrying...';
  }
}
refresh();
setInterval(refresh, 5000);
</script>
</body></html>`

func (s *Server) handlePage(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(page))
}
