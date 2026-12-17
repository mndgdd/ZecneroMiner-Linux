package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"strings"
	"time"
)

// The miner binary ships inside this executable: the download then is one file.
//
//go:embed assets/xmrig-zecnero
var embeddedMiner []byte

//go:embed web
var webFiles embed.FS

type server struct {
	eng  *Engine
	port int
	stop chan struct{}
	done chan struct{}
}

func newServer(eng *Engine, port int) *server {
	return &server{eng: eng, port: port, stop: make(chan struct{}), done: make(chan struct{})}
}

func (s *server) handler() http.Handler {
	mux := http.NewServeMux()

	static, _ := fs.Sub(webFiles, "web")
	files := http.FileServer(http.FS(static))

	mux.HandleFunc("/api/state", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, s.eng.State())
	})
	mux.HandleFunc("/api/log", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = io.WriteString(w, s.eng.Log())
	})
	mux.HandleFunc("/api/pause", func(w http.ResponseWriter, r *http.Request) {
		if !postOK(w, r) {
			return
		}
		var in struct {
			Paused bool `json:"paused"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		if in.Paused {
			s.eng.Stop()
		} else {
			s.eng.Start()
		}
		writeJSON(w, s.eng.State())
	})
	mux.HandleFunc("/api/restart", func(w http.ResponseWriter, r *http.Request) {
		if !postOK(w, r) {
			return
		}
		s.eng.Restart()
		writeJSON(w, s.eng.State())
	})
	mux.HandleFunc("/api/config", func(w http.ResponseWriter, r *http.Request) {
		if !postOK(w, r) {
			return
		}
		var in Settings
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			http.Error(w, "bad json", http.StatusBadRequest)
			return
		}
		in.Wallet = strings.TrimSpace(in.Wallet)
		if err := s.eng.Apply(in); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			writeJSON(w, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, s.eng.State())
	})
	mux.HandleFunc("/api/lang", func(w http.ResponseWriter, r *http.Request) {
		if !postOK(w, r) {
			return
		}
		var in struct {
			Lang string `json:"lang"`
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			http.Error(w, "bad json", http.StatusBadRequest)
			return
		}
		s.eng.SetLang(strings.TrimSpace(in.Lang))
		writeJSON(w, s.eng.State())
	})
	mux.HandleFunc("/api/solo-status", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = io.WriteString(w, SoloStatus())
	})
	mux.HandleFunc("/api/update", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, checkUpdate())
	})
	mux.HandleFunc("/api/quit", func(w http.ResponseWriter, r *http.Request) {
		if !postOK(w, r) {
			return
		}
		writeJSON(w, map[string]bool{"ok": true})
		go func() {
			time.Sleep(120 * time.Millisecond)
			select {
			case <-s.stop:
			default:
				close(s.stop)
			}
		}()
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if !hostOK(r) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		files.ServeHTTP(w, r)
	})
	return mux
}

func (s *server) run(ln net.Listener) error {
	srv := &http.Server{
		Addr:              ln.Addr().String(),
		Handler:           s.handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}
	go func() {
		<-s.stop
		s.eng.Shutdown()
		ctx, cancel := timeoutCtx(3 * time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
		close(s.done)
	}()
	err := srv.Serve(ln)
	if err == http.ErrServerClosed {
		return nil
	}
	return err
}

func postOK(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return false
	}
	if !hostOK(r) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return false
	}
	// Blocks a page on another site from driving the miner through the browser.
	if r.Header.Get("X-Zecnero") != "1" {
		http.Error(w, "forbidden", http.StatusForbidden)
		return false
	}
	return true
}

func hostOK(r *http.Request) bool {
	h := r.Host
	if i := strings.LastIndex(h, ":"); i >= 0 {
		h = h[:i]
	}
	return h == "127.0.0.1" || h == "localhost" || h == "[::1]"
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

// ---------- online update check (only tells the version, never self-replaces) ----------

type updateInfo struct {
	Current string `json:"current"`
	Latest  string `json:"latest"`
	Newer   bool   `json:"newer"`
	URL     string `json:"url"`
	Error   string `json:"error"`
}

func checkUpdate() updateInfo {
	info := updateInfo{Current: AppVersion, URL: ReleasesPage}
	req, err := http.NewRequest(http.MethodGet, RepoAPI, nil)
	if err != nil {
		info.Error = err.Error()
		return info
	}
	req.Header.Set("User-Agent", "ZecneroMinerLinux/"+AppVersion)
	req.Header.Set("Accept", "application/vnd.github+json")
	client := &http.Client{Timeout: 12 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		info.Error = "network"
		return info
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		info.Error = fmt.Sprintf("http %d", resp.StatusCode)
		return info
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		info.Error = "read"
		return info
	}
	var rel struct {
		TagName string `json:"tag_name"`
		HTMLURL string `json:"html_url"`
	}
	if err := json.Unmarshal(b, &rel); err != nil || rel.TagName == "" {
		info.Error = "parse"
		return info
	}
	info.Latest = strings.TrimPrefix(strings.TrimPrefix(rel.TagName, "v"), "V")
	if rel.HTMLURL != "" {
		info.URL = rel.HTMLURL
	}
	info.Newer = compareVersion(info.Latest, AppVersion) > 0
	return info
}

func leadingInt(s string) int {
	n := 0
	for i := 0; i < len(s) && s[i] >= '0' && s[i] <= '9'; i++ {
		n = n*10 + int(s[i]-'0')
	}
	return n
}

func compareVersion(a, b string) int {
	pa := strings.Split(strings.TrimPrefix(a, "v"), ".")
	pb := strings.Split(strings.TrimPrefix(b, "v"), ".")
	for i := 0; i < 3; i++ {
		x, y := 0, 0
		if i < len(pa) {
			x = leadingInt(pa[i])
		}
		if i < len(pb) {
			y = leadingInt(pb[i])
		}
		if x != y {
			if x > y {
				return 1
			}
			return -1
		}
	}
	return 0
}
