// Cortador de áudio MP4 → MP3: servidor local que entrega o editor (index.html)
// e dá acesso às pastas de vídeos e de saída. Só atende 127.0.0.1 com um token aleatório.
package main

import (
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

//go:embed index.html
var page []byte

// Pastas padrão usadas na primeira vez (depois valem as escolhidas no programa).
const (
	defaultVideoDir = `D:\NVIDIA_Imagens`
	defaultOutDir   = `D:\OneDrive\Musicas\Discord Playboard`
)

var videoExt = map[string]bool{".mp4": true, ".m4v": true, ".mov": true, ".m4a": true}

type config struct {
	VideoDir string `json:"videoDir"`
	OutDir   string `json:"outDir"`
}

var (
	cfgMu sync.Mutex
	cfg   config
)

func configPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = "."
	}
	return filepath.Join(dir, "CortadorAudio", "config.json")
}

func loadConfig() {
	cfg = config{VideoDir: defaultVideoDir, OutDir: defaultOutDir}
	if b, err := os.ReadFile(configPath()); err == nil {
		json.Unmarshal(b, &cfg)
	}
}

func saveConfig() error {
	p := configPath()
	os.MkdirAll(filepath.Dir(p), 0o755)
	b, _ := json.MarshalIndent(cfg, "", "  ")
	return os.WriteFile(p, b, 0o644)
}

func isDir(p string) bool { st, err := os.Stat(p); return err == nil && st.IsDir() }

func cfgJSON() map[string]any {
	return map[string]any{
		"videoDir": cfg.VideoDir, "outDir": cfg.OutDir,
		"videoDirExists": isDir(cfg.VideoDir), "outDirExists": isDir(cfg.OutDir),
	}
}

// uniquePath returns p, or "nome (2).mp3", "nome (3).mp3"… if it already exists.
func uniquePath(p string) string {
	if _, err := os.Stat(p); err != nil {
		return p
	}
	ext := filepath.Ext(p)
	base := strings.TrimSuffix(p, ext)
	for i := 2; ; i++ {
		q := fmt.Sprintf("%s (%d)%s", base, i, ext)
		if _, err := os.Stat(q); err != nil {
			return q
		}
	}
}

// Platform hooks (Windows dialogs); stubs elsewhere.
var (
	pickFolder func(title, initial string) string
	saveAsFile func(suggested string) string
	revealFile func(path string)
)

type entry struct {
	Name  string `json:"name"`
	Path  string `json:"path"`
	Dir   bool   `json:"dir"`
	Size  int64  `json:"size"`
	Mtime int64  `json:"mtime"`
}

func newToken() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// startServer serves the editor and the API; it returns the URL to open.
func startServer() (string, error) {
	loadConfig()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	token := newToken()
	mux := http.NewServeMux()
	reply := func(w http.ResponseWriter, v any) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(v)
	}
	guard := func(h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Query().Get("t") != token {
				http.Error(w, "acesso negado", http.StatusForbidden)
				return
			}
			h(w, r)
		}
	}

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(page)
	})

	mux.HandleFunc("/api/config", guard(func(w http.ResponseWriter, r *http.Request) {
		cfgMu.Lock()
		defer cfgMu.Unlock()
		reply(w, cfgJSON())
	}))

	mux.HandleFunc("/api/pick", guard(func(w http.ResponseWriter, r *http.Request) {
		kind := r.URL.Query().Get("kind")
		cfgMu.Lock()
		initial, title := cfg.VideoDir, "Escolha a pasta dos vídeos"
		if kind == "out" {
			initial, title = cfg.OutDir, "Escolha a pasta onde salvar os MP3"
		}
		cfgMu.Unlock()
		p := ""
		if pickFolder != nil {
			p = pickFolder(title, initial)
		}
		if p == "" {
			reply(w, map[string]any{"cancelled": true})
			return
		}
		cfgMu.Lock()
		defer cfgMu.Unlock()
		if kind == "out" {
			cfg.OutDir = p
		} else {
			cfg.VideoDir = p
		}
		saveConfig()
		reply(w, cfgJSON())
	}))

	mux.HandleFunc("/api/list", guard(func(w http.ResponseWriter, r *http.Request) {
		dir := r.URL.Query().Get("dir")
		items, err := os.ReadDir(dir)
		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		var dirs, files []entry
		for _, it := range items {
			name := it.Name()
			if strings.HasPrefix(name, ".") || strings.HasPrefix(name, "$") {
				continue
			}
			info, err := it.Info()
			if err != nil {
				continue
			}
			e := entry{Name: name, Path: filepath.Join(dir, name), Dir: it.IsDir(), Size: info.Size(), Mtime: info.ModTime().UnixMilli()}
			if e.Dir {
				dirs = append(dirs, e)
			} else if videoExt[strings.ToLower(filepath.Ext(name))] {
				files = append(files, e)
			}
		}
		sort.Slice(dirs, func(i, j int) bool { return strings.ToLower(dirs[i].Name) < strings.ToLower(dirs[j].Name) })
		sort.Slice(files, func(i, j int) bool { return files[i].Mtime > files[j].Mtime }) // newest first
		reply(w, map[string]any{"dir": dir, "entries": append(append([]entry{}, dirs...), files...)})
	}))

	mux.HandleFunc("/api/file", guard(func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Query().Get("path")
		if !videoExt[strings.ToLower(filepath.Ext(p))] {
			http.Error(w, "tipo de arquivo não permitido", http.StatusForbidden)
			return
		}
		http.ServeFile(w, r, p) // supports Range, so the video preview streams
	}))

	mux.HandleFunc("/api/save", guard(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			reply(w, map[string]any{"error": "método inválido"})
			return
		}
		data, err := io.ReadAll(io.LimitReader(r.Body, 512<<20))
		if err != nil {
			reply(w, map[string]any{"error": err.Error()})
			return
		}
		name := filepath.Base(r.URL.Query().Get("name"))
		if name == "." || name == string(filepath.Separator) || name == "" {
			name = "audio.mp3"
		}
		cfgMu.Lock()
		out := cfg.OutDir
		cfgMu.Unlock()
		var path string
		if r.URL.Query().Get("ask") == "1" || out == "" {
			if saveAsFile == nil {
				reply(w, map[string]any{"error": "janela de salvar indisponível"})
				return
			}
			path = saveAsFile(filepath.Join(out, name))
			if path == "" {
				reply(w, map[string]any{"cancelled": true})
				return
			}
		} else {
			if err := os.MkdirAll(out, 0o755); err != nil {
				reply(w, map[string]any{"error": err.Error()})
				return
			}
			path = uniquePath(filepath.Join(out, name))
		}
		if err := os.WriteFile(path, data, 0o644); err != nil {
			reply(w, map[string]any{"error": err.Error()})
			return
		}
		reply(w, map[string]any{"ok": true, "path": path})
	}))

	mux.HandleFunc("/api/reveal", guard(func(w http.ResponseWriter, r *http.Request) {
		if revealFile != nil {
			revealFile(r.URL.Query().Get("path"))
		}
		reply(w, map[string]any{"ok": true})
	}))

	go http.Serve(ln, mux)
	return "http://" + ln.Addr().String() + "/?t=" + token, nil
}
