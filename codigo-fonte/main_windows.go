//go:build windows

// Janela do Windows (WebView2) e as janelas nativas de pasta e de "Salvar como".
package main

import (
	"os/exec"
	"syscall"
	"unicode/utf16"
	"unsafe"

	webview "github.com/jchv/go-webview2"
)

var (
	comdlg32          = syscall.NewLazyDLL("comdlg32.dll")
	getSaveFileName   = comdlg32.NewProc("GetSaveFileNameW")
	shell32           = syscall.NewLazyDLL("shell32.dll")
	shBrowseForFolder = shell32.NewProc("SHBrowseForFolderW")
	shGetPathFromIDL  = shell32.NewProc("SHGetPathFromIDListW")
	ole32             = syscall.NewLazyDLL("ole32.dll")
	coTaskMemFree     = ole32.NewProc("CoTaskMemFree")
	user32            = syscall.NewLazyDLL("user32.dll")
	messageBox        = user32.NewProc("MessageBoxW")
	sendMessage       = user32.NewProc("SendMessageW")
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

type browseInfo struct {
	hwndOwner      uintptr
	pidlRoot       uintptr
	pszDisplayName *uint16
	lpszTitle      *uint16
	ulFlags        uint32
	lpfn           uintptr
	lParam         uintptr
	iImage         int32
}

func u16z(s string) []uint16 { return append(utf16.Encode([]rune(s)), 0) }

var w webview.WebView

func hwnd() uintptr { return uintptr(w.Window()) }

// onUI runs f on the window's thread and waits for it (dialogs must be modal to the window).
func onUI(f func()) {
	done := make(chan struct{})
	w.Dispatch(func() { f(); close(done) })
	<-done
}

func saveDialog(suggested string) string {
	buf := make([]uint16, 1024)
	copy(buf, utf16.Encode([]rune(suggested))) // full path: opens in the default folder
	filter := append(utf16.Encode([]rune("Áudio MP3 (*.mp3)\x00*.mp3\x00")), 0, 0)
	title, ext := u16z("Salvar MP3"), u16z("mp3")
	ofn := openFileName{
		lpstrFilter: &filter[0], nFilterIndex: 1,
		lpstrFile: &buf[0], nMaxFile: uint32(len(buf)),
		lpstrTitle: &title[0], lpstrDefExt: &ext[0],
		flags: 0x2 | 0x8 | 0x800, // OVERWRITEPROMPT | NOCHANGEDIR | PATHMUSTEXIST
	}
	ofn.lStructSize = uint32(unsafe.Sizeof(ofn))
	var path string
	onUI(func() {
		ofn.hwndOwner = hwnd()
		if r, _, _ := getSaveFileName.Call(uintptr(unsafe.Pointer(&ofn))); r != 0 {
			path = syscall.UTF16ToString(buf)
		}
	})
	return path
}

var (
	initialFolder []uint16
	browseCB      = syscall.NewCallback(func(h, msg, lp, data uintptr) uintptr {
		if msg == 1 && len(initialFolder) > 1 { // BFFM_INITIALIZED → BFFM_SETSELECTIONW
			sendMessage.Call(h, 0x467, 1, uintptr(unsafe.Pointer(&initialFolder[0])))
		}
		return 0
	})
)

func folderDialog(title, initial string) string {
	var path string
	onUI(func() {
		initialFolder = u16z(initial)
		t := u16z(title)
		name := make([]uint16, 260)
		bi := browseInfo{
			hwndOwner: hwnd(), pszDisplayName: &name[0], lpszTitle: &t[0],
			ulFlags: 0x1 | 0x10 | 0x40, // RETURNONLYFSDIRS | EDITBOX | NEWDIALOGSTYLE
			lpfn:    browseCB,
		}
		pidl, _, _ := shBrowseForFolder.Call(uintptr(unsafe.Pointer(&bi)))
		if pidl == 0 {
			return
		}
		defer coTaskMemFree.Call(pidl)
		buf := make([]uint16, 1024)
		if r, _, _ := shGetPathFromIDL.Call(pidl, uintptr(unsafe.Pointer(&buf[0]))); r != 0 {
			path = syscall.UTF16ToString(buf)
		}
	})
	return path
}

func reveal(path string) {
	cmd := exec.Command("explorer.exe")
	cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: `explorer.exe /select,"` + path + `"`}
	cmd.Start()
}

func alert(text string) {
	t, c := u16z(text), u16z("Cortador de áudio")
	messageBox.Call(0, uintptr(unsafe.Pointer(&t[0])), uintptr(unsafe.Pointer(&c[0])), 0x10)
}

func main() {
	pickFolder, saveAsFile, revealFile = folderDialog, saveDialog, reveal
	url, err := startServer()
	if err != nil {
		alert("Não foi possível iniciar: " + err.Error())
		return
	}
	w = webview.NewWithOptions(webview.WebViewOptions{
		AutoFocus: true,
		WindowOptions: webview.WindowOptions{
			Title: "Cortador de áudio MP4 → MP3", Width: 1440, Height: 960, Center: true,
		},
	})
	if w == nil {
		alert("Este programa precisa do Microsoft Edge WebView2, que já vem no Windows 10 e 11.\nSe faltar, instale em: https://go.microsoft.com/fwlink/p/?LinkId=2124703")
		return
	}
	defer w.Destroy()
	w.Navigate(url)
	w.Run()
}
