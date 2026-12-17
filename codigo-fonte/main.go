// Cortador de áudio MP4 → MP3: janela Windows (WebView2) que mostra o editor embutido.
package main

import (
	_ "embed"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"syscall"
	"unicode/utf16"
	"unsafe"

	webview "github.com/jchv/go-webview2"
)

//go:embed index.html
var page []byte

var (
	comdlg32        = syscall.NewLazyDLL("comdlg32.dll")
	getSaveFileName = comdlg32.NewProc("GetSaveFileNameW")
	user32          = syscall.NewLazyDLL("user32.dll")
	messageBox      = user32.NewProc("MessageBoxW")
)

type openFileName struct {
	lStructSize       uint32
	hwndOwner         uintptr
	hInstance         uintptr
	lpstrFilter       *uint16
	lpstrCustomFilter *uint16
	nMaxCustFilter    uint32
	nFilterIndex      uint32
	lpstrFile         *uint16
	nMaxFile          uint32
	lpstrFileTitle    *uint16
	nMaxFileTitle     uint32
	lpstrInitialDir   *uint16
	lpstrTitle        *uint16
	flags             uint32
	nFileOffset       uint16
	nFileExtension    uint16
	lpstrDefExt       *uint16
	lCustData         uintptr
	lpfnHook          uintptr
	lpTemplateName    *uint16
	pvReserved        uintptr
	dwReserved        uint32
	flagsEx           uint32
}

func u16(s string) []uint16 { return utf16.Encode([]rune(s)) }

// saveDialog shows the native "Salvar como" dialog; returns "" if cancelled.
func saveDialog(owner uintptr, name string) string {
	buf := make([]uint16, 1024)
	copy(buf, u16(name))
	filter := append(u16("Áudio MP3 (*.mp3)\x00*.mp3\x00\x00"), 0)
	title := append(u16("Salvar MP3"), 0)
	ext := append(u16("mp3"), 0)
	ofn := openFileName{
		hwndOwner:    owner,
		lpstrFilter:  &filter[0],
		nFilterIndex: 1,
		lpstrFile:    &buf[0],
		nMaxFile:     uint32(len(buf)),
		lpstrTitle:   &title[0],
		lpstrDefExt:  &ext[0],
		flags:        0x2 | 0x8 | 0x800, // OVERWRITEPROMPT | NOCHANGEDIR | PATHMUSTEXIST
	}
	ofn.lStructSize = uint32(unsafe.Sizeof(ofn))
	r, _, _ := getSaveFileName.Call(uintptr(unsafe.Pointer(&ofn)))
	if r == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf)
}

func alert(text string) {
	t, _ := syscall.UTF16PtrFromString(text)
	c, _ := syscall.UTF16PtrFromString("Cortador de áudio")
	messageBox.Call(0, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(c)), 0x10)
}

func main() {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		alert("Não foi possível iniciar: " + err.Error())
		return
	}
	var w webview.WebView

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(rw http.ResponseWriter, r *http.Request) {
		rw.Header().Set("Content-Type", "text/html; charset=utf-8")
		rw.Write(page)
	})
	mux.HandleFunc("/save", func(rw http.ResponseWriter, r *http.Request) {
		rw.Header().Set("Content-Type", "application/json")
		reply := func(v map[string]any) { json.NewEncoder(rw).Encode(v) }
		if r.Method != http.MethodPost {
			reply(map[string]any{"error": "método inválido"})
			return
		}
		data, err := io.ReadAll(io.LimitReader(r.Body, 512<<20))
		if err != nil {
			reply(map[string]any{"error": err.Error()})
			return
		}
		name := filepath.Base(r.URL.Query().Get("name"))
		done := make(chan string)
		w.Dispatch(func() { done <- saveDialog(uintptr(w.Window()), name) })
		path := <-done
		if path == "" {
			reply(map[string]any{"cancelled": true})
			return
		}
		if err := os.WriteFile(path, data, 0o644); err != nil {
			reply(map[string]any{"error": err.Error()})
			return
		}
		reply(map[string]any{"ok": true, "path": path})
	})
	go http.Serve(ln, mux)

	w = webview.NewWithOptions(webview.WebViewOptions{
		AutoFocus: true,
		WindowOptions: webview.WindowOptions{
			Title:  "Cortador de áudio MP4 → MP3",
			Width:  1280,
			Height: 900,
			Center: true,
		},
	})
	if w == nil {
		alert("Este programa precisa do Microsoft Edge WebView2, que já vem no Windows 10 e 11.\nSe faltar, instale em: https://go.microsoft.com/fwlink/p/?LinkId=2124703")
		return
	}
	defer w.Destroy()
	w.Navigate("http://" + ln.Addr().String() + "/")
	w.Run()
}
