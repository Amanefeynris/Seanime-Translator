package main

import (
	"fmt"
	. "github.com/lxn/win"
	"net"
	"net/http"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

var user = syscall.NewLazyDLL("user32.dll")
var tray NOTIFYICONDATA
var box, url HWND
var menu HMENU

func str(s string) *uint16  { return syscall.StringToUTF16Ptr(s) }
func ptr(p *uint16) uintptr { return uintptr(unsafe.Pointer(p)) }
func proc(h HWND, m uint32, w, l uintptr) uintptr {
	switch m {
	case WM_PAINT:
		paint(h)
	case WM_ERASEBKGND:
		return 1
	case WM_DRAWITEM:
		button((*DRAWITEMSTRUCT)(unsafe.Pointer(l)))
		return 1
	case WM_CTLCOLORSTATIC, WM_CTLCOLOREDIT:
		SetBkColor(HDC(w), col(well))
		SetTextColor(HDC(w), col(ink))
		return uintptr(inputBrush)
	case WM_CLOSE:
		if tray.UID != 0 {
			ShowWindow(h, 0)
		} else {
			DestroyWindow(h)
		}
	case WM_DESTROY:
		Shell_NotifyIcon(2, &tray)
		PostQuitMessage(0)
	case WM_APP + 1:
		if l == WM_RBUTTONUP {
			var p POINT
			GetCursorPos(&p)
			SetForegroundWindow(h)
			TrackPopupMenu(menu, 2, p.X, p.Y, 0, h, nil)
		} else if l == WM_LBUTTONUP {
			ShowWindow(h, 9)
			SetForegroundWindow(h)
		}
	case WM_COMMAND:
		switch w & 65535 {
		case 1:
			ShowWindow(h, 9)
			SetForegroundWindow(h)
		case 2:
			DestroyWindow(h)
		case 3, 7:
			copyField(uint32(w & 65535))
		case 5:
			if !ShellExecute(h, str("open"), str("https://aistudio.google.com/apikey"), nil, nil, 1) {
				MessageBox(h, str("Abre https://aistudio.google.com/apikey en tu navegador."), str("Google AI Studio"), 48)
			}
		case 6, 8:
			switchPage(h, w&65535 == 6)
		case 15:
			on := !onlyCache.Load()
			onlyCache.Store(on)
			if on {
				set("Solo caché · No se iniciarán llamadas a Gemini.")
			} else {
				set("Gemini disponible para líneas nuevas.")
			}
			InvalidateRect(controls[15], nil, false)
			InvalidateRect(h, nil, false)
		case 11, 12, 13, 14:
			settings(h, uint32(w&65535))
			InvalidateRect(h, nil, false)
		case 4:
			applyKey(h)
		}
	case WM_TIMER:
		if !IsWindowVisible(h) || IsIconic(h) {
			return 0
		}
		animate(h)
		mu.Lock()
		s := fmt.Sprintf("%s\r\nSolicitudes locales  %d     Gemini  %d     Caché  %d", status, received, calls, hits)
		mu.Unlock()
		if s != last {
			last = s
			InvalidateRect(h, nil, false)
		}
	default:
		return DefWindowProc(h, m, w, l)
	}
	return 0
}
func main() {
	runtime.LockOSThread()
	title := str("Seanime Translator")
	ln, e := net.Listen("tcp4", addr)
	if e != nil {
		MessageBox(0, str("Puerto 5678 ocupado. Revisa si ya está abierto junto al reloj."), title, 16)
		return
	}
	prefs()
	inst := GetModuleHandle(nil)
	wc := WNDCLASSEX{HInstance: inst, LpszClassName: title, LpfnWndProc: syscall.NewCallback(proc), HbrBackground: HBRUSH(GetStockObject(0)), HCursor: LoadCursor(0, MAKEINTRESOURCE(32512)), HIcon: LoadIcon(inst, MAKEINTRESOURCE(1))}
	logo = HICON(LoadImage(inst, MAKEINTRESOURCE(1), 1, 64, 64, 0))
	wc.HIconSm = HICON(LoadImage(inst, MAKEINTRESOURCE(1), 1, 16, 16, 0))
	wc.CbSize = uint32(unsafe.Sizeof(wc))
	RegisterClassEx(&wc)
	style := uint32(WS_CAPTION | WS_SYSMENU | WS_MINIMIZEBOX | WS_CLIPCHILDREN)
	r := RECT{0, 0, 552, 590}
	user.NewProc("AdjustWindowRect").Call(uintptr(unsafe.Pointer(&r)), uintptr(style), 0)
	h := CreateWindowEx(0, title, title, style, 80, 60, r.Right-r.Left, r.Bottom-r.Top, 0, 0, inst, nil)
	if h == 0 {
		MessageBox(0, str("No se pudo crear la ventana."), title, 16)
		return
	}
	font := func(size, weight int32) uintptr {
		f := LOGFONT{LfHeight: size, LfWeight: weight}
		copy(f.LfFaceName[:], syscall.StringToUTF16("Segoe UI"))
		return uintptr(CreateFontIndirect(&f))
	}
	dark := int32(1)
	syscall.NewLazyDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute").Call(uintptr(h), 20, uintptr(unsafe.Pointer(&dark)), 4)
	fonts = [5]uintptr{font(-13, 400), font(-14, 400), font(-15, 600), font(-23, 650), font(-22, 600)}
	normal := fonts[2]
	add := func(c, t string, x, y, width, height int32, style uint32, id HMENU) HWND {
		a := CreateWindowEx(0, str(c), str(t), WS_VISIBLE|WS_CHILD|style, x, y, width, height, h, id, inst, nil)
		SendMessage(a, WM_SETFONT, normal, 1)
		return a
	}
	url = add("EDIT", "", 0, 0, 1, 1, ES_READONLY, 0)
	ShowWindow(url, 0)
	box = add("EDIT", key, 54, 462, 294, 22, ES_AUTOHSCROLL|ES_PASSWORD, 0)
	for id, b := range widgets {
		controls[id] = add("BUTTON", b.name, b.x, b.y, b.w, b.h, BS_OWNERDRAW, HMENU(id))
	}
	switchPage(h, false)
	if key != "" {
		status = "Clave cargada. Esperando a Seanime."
	}
	menu = CreatePopupMenu()
	for i, s := range []string{"Abrir Seanime Translator", "Salir"} {
		user.NewProc("AppendMenuW").Call(uintptr(menu), 0, uintptr(i+1), ptr(str(s)))
	}
	tray = NOTIFYICONDATA{HWnd: h, UID: 1, UFlags: 7, UCallbackMessage: WM_APP + 1, HIcon: wc.HIconSm}
	tray.CbSize = uint32(unsafe.Sizeof(tray))
	copy(tray.SzTip[:], syscall.StringToUTF16("Seanime Translator"))
	if !Shell_NotifyIcon(0, &tray) {
		tray.UID = 0
		MessageBox(h, str("Sin icono de bandeja. La X cerrará el programa."), title, 48)
	}
	user.NewProc("SetTimer").Call(uintptr(h), 1, 80, 0)
	server := http.Server{Handler: http.HandlerFunc(handler), ReadTimeout: 10 * time.Second, IdleTimeout: 60 * time.Second}
	go func() {
		if server.Serve(ln) != nil {
			set("Se detuvo el servidor. Reinicia el programa.")
		}
	}()
	if !hidden || tray.UID == 0 || key == "" {
		ShowWindow(h, 5)
	}
	var msg MSG
	for GetMessage(&msg, 0, 0, 0) > 0 {
		TranslateMessage(&msg)
		DispatchMessage(&msg)
	}
}
