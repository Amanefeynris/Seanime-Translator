package main

import (
	"fmt"
	. "github.com/lxn/win"
	"strings"
	"syscall"
	"time"
)

var gdi = syscall.NewLazyDLL("gdi32.dll")
var fonts [5]uintptr
var logo HICON
var last string

const bg = 0x0e0e11
const panel = 0x19191f
const ink = 0xf6f5fd
const muted = 0xaaaab9
const well = 0x101014
const purple = 0xb2a1ff

func col(c int) COLORREF { return COLORREF((c&255)<<16 | c&65280 | c>>16) }
func brush(c int) HBRUSH {
	b, _, _ := gdi.NewProc("CreateSolidBrush").Call(uintptr(col(c)))
	return HBRUSH(b)
}

var inputBrush = brush(well)

func rect(d HDC, x, y, w, h, r int32, c int) {
	b := HGDIOBJ(brush(c))
	old := SelectObject(d, b)
	p := SelectObject(d, GetStockObject(8))
	RoundRect(d, x, y, x+w+1, y+h+1, r*2, r*2)
	SelectObject(d, p)
	SelectObject(d, old)
	DeleteObject(b)
}
func label(d HDC, s string, x, y, w, h int32, f, c int, align uint32) {
	SelectObject(d, HGDIOBJ(fonts[f]))
	SetBkMode(d, 1)
	SetTextColor(d, col(c))
	r := RECT{x, y, x + w, y + h}
	DrawTextEx(d, str(s), -1, &r, align|DT_NOPREFIX|DT_SINGLELINE|DT_VCENTER|DT_END_ELLIPSIS, nil)
}

type widget struct {
	name       string
	x, y, w, h int32
}

var widgets = map[uint32]widget{
	8: {"Conexión", 28, 88, 246, 34}, 6: {"Ajustes", 278, 88, 246, 34},
	3: {"Copiar URL", 42, 193, 468, 40}, 7: {"Copiar modelo", 42, 241, 468, 40},
	5: {"Obtener clave en Google AI Studio", 242, 410, 268, 32}, 4: {"Aplicar y probar", 370, 452, 140, 42},
	11: {"Recordar clave", 42, 158, 468, 64}, 12: {"Iniciar con Windows", 42, 228, 468, 64}, 13: {"Abrir en la bandeja", 42, 298, 468, 64}, 14: {"Limpiar caché", 351, 408, 159, 40},
	15: {"Solo caché", 42, 405, 287, 46},
}
var controls = map[uint32]HWND{}
var hover, slide [16]int
var prefsOpen bool
var until [16]time.Time
var fields = map[uint32]string{3: "http://" + addr + "/v1", 7: "anime-translator"}

func copyField(id uint32) {
	SendMessage(url, WM_SETTEXT, 0, ptr(str(fields[id])))
	SendMessage(url, EM_SETSEL, 0, ^uintptr(0))
	seq := user.NewProc("GetClipboardSequenceNumber")
	before, _, _ := seq.Call()
	SendMessage(url, WM_COPY, 0, 0)
	after, _, _ := seq.Call()
	if before == after {
		set("No se pudo copiar. Inténtalo otra vez.")
		return
	}
	until[id] = time.Now().Add(1400 * time.Millisecond)
	InvalidateRect(controls[id], nil, false)
}
func switchPage(h HWND, on bool) {
	prefsOpen = on
	for id, c := range controls {
		show := int32(0)
		if id == 8 || id == 6 || (id >= 11) == on {
			show = 5
		}
		ShowWindow(c, show)
		InvalidateRect(c, nil, false)
	}
	if on {
		ShowWindow(box, 0)
	} else {
		ShowWindow(box, 5)
	}
	InvalidateRect(h, nil, false)
}
func mix(a, b, n int) int {
	v := 0
	for k := 0; k < 24; k += 8 {
		v |= (((a>>k&255)*(8-n) + (b>>k&255)*n) / 8) << k
	}
	return v
}
func animate(h HWND) {
	var p POINT
	GetCursorPos(&p)
	raw, _, _ := user.NewProc("WindowFromPoint").Call(uintptr(uint32(p.X)) | uintptr(uint32(p.Y))<<32)
	cur := HWND(raw)
	busy := false
	step := func(x *int, on bool) bool {
		old := *x
		if on {
			*x = min(8, old+1)
		} else {
			*x = max(0, old-1)
		}
		return old != *x
	}
	for id, c := range controls {
		if !IsWindowVisible(c) {
			continue
		}
		changed := step(&hover[id], cur == c)
		if id >= 11 && id <= 13 {
			changed = step(&slide[id], []bool{remember, startup, hidden}[id-11]) || changed
		}
		if !until[id].IsZero() && time.Now().After(until[id]) {
			until[id] = time.Time{}
			changed = true
		}
		if changed {
			busy = true
			InvalidateRect(c, nil, false)
		}
	}
	ms := uintptr(80)
	if busy {
		ms = 16
	}
	user.NewProc("SetTimer").Call(uintptr(h), 1, ms, 0)
}
func card(d HDC, y, height int32) {
	for i := int32(6); i > 0; i-- {
		rect(d, 24-i, y+4-i/2, 504+2*i, height+i, 16+i, mix(bg, 0x030305, 7-int(i)))
	}
	rect(d, 24, y, 504, height, 16, 0x2b2b34)
	rect(d, 25, y+1, 502, height-2, 15, panel)
}
func button(a *DRAWITEMSTRUCT) {
	w, h, id := a.RcItem.Right, a.RcItem.Bottom, a.CtlID
	d := CreateCompatibleDC(a.HDC)
	b := CreateCompatibleBitmap(a.HDC, w, h)
	old := SelectObject(d, HGDIOBJ(b))
	n := hover[id]
	if a.ItemState&1 != 0 {
		n = 8
	}
	rect(d, 0, 0, w, h, 0, panel)
	switch id {
	case 15:
		c, t := mix(0x2b2937, 0x42385e, n), ink
		s := "Solo caché   ·   Desactivado"
		if onlyCache.Load() {
			c = 0x19372f
			t = 0x85ebc4
			s = "Solo caché   ·   Activado"
		}
		rect(d, 0, 0, w, h, 10, c)
		label(d, s, 0, 0, w, h, 2, t, 1)
	case 6, 8:
		rect(d, 0, 0, w, h, 0, 0x16161b)
		c, t := mix(0x16161b, 0x23232d, n), muted
		if (id == 6) == prefsOpen {
			c = 0x373149
			t = 0xe1d9ff
		}
		rect(d, 0, 0, w, h, 9, c)
		label(d, widgets[id].name, 0, 0, w, h, 2, t, 1)
	case 3, 7:
		rect(d, 0, 0, w, h, 9, mix(0x30303a, 0x8568dc, n))
		rect(d, 1, 1, w-2, h-2, 8, mix(well, 0x231f32, n))
		name := "Base URL"
		if id == 7 {
			name = "Model"
		}
		label(d, name, 13, 0, 78, h, 0, muted, 0)
		label(d, fields[id], 93, 0, 260, h, 2, ink, 0)
		if !until[id].IsZero() {
			label(d, "✓  Copiado", 340, 0, 114, h, 1, 0x76e1b6, 2)
		} else {
			label(d, "Copiar", 353, 0, 78, h, 1, purple, 2)
			for i := int32(0); i < 5; i += 4 {
				rect(d, 440+i, 12+i, 10, 12, 2, purple)
				rect(d, 441+i, 13+i, 8, 10, 1, mix(well, 0x231f32, n))
			}
		}
	case 5:
		label(d, "Obtener clave en Google AI Studio  ↗", 0, 0, w, h, 1, mix(purple, ink, n), 2)
	case 11, 12, 13:
		rect(d, 0, 0, w, h, 9, mix(panel, 0x252431, n))
		label(d, widgets[id].name, 10, 5, 390, 26, 2, ink, 0)
		label(d, []string{"Cifrar y guardar la clave aplicada en tu usuario de Windows.", "Abrir el traductor al iniciar sesión en este equipo.", "Ocultar la ventana al abrir si ya hay una clave."}[id-11], 10, 30, 400, 24, 0, muted, 0)
		rect(d, 411, 20, 46, 24, 12, mix(0x44444e, 0x8361ee, slide[id]))
		rect(d, 414+int32(22*slide[id]/8), 23, 18, 18, 9, ink)
	default:
		c := mix(0x7151de, 0x9176ff, n)
		if id == 14 {
			c = mix(0x3b2833, 0x76354a, n)
		}
		if a.ItemState&1 != 0 {
			c = mix(c, well, 3)
		}
		rect(d, 0, 0, w, h, 10, c)
		label(d, widgets[id].name, 0, 0, w, h, 2, ink, 1)
	}
	BitBlt(a.HDC, 0, 0, w, h, d, 0, 0, SRCCOPY)
	SelectObject(d, old)
	DeleteObject(HGDIOBJ(b))
	DeleteDC(d)
}
func paint(h HWND) {
	var ps PAINTSTRUCT
	dc := BeginPaint(h, &ps)
	d := CreateCompatibleDC(dc)
	b := CreateCompatibleBitmap(dc, 552, 590)
	old := SelectObject(d, HGDIOBJ(b))
	mu.Lock()
	msg, local, remote, saved := status, received, calls, hits
	mu.Unlock()
	rect(d, 0, 0, 552, 590, 0, bg)
	DrawIconEx(d, 24, 15, logo, 54, 54, 0, 0, 3)
	label(d, "Seanime Translator", 92, 13, 294, 32, 3, ink, 0)
	if onlyCache.Load() {
		label(d, "Solo caché", 292, 44, 95, 22, 0, purple, 2)
	}
	label(d, "Subtítulos en español latino", 93, 44, 270, 22, 1, muted, 0)
	rect(d, 392, 26, 136, 30, 15, 0x152d26)
	rect(d, 405, 37, 8, 8, 4, 0x65dfaf)
	label(d, "Servidor activo", 421, 26, 105, 30, 0, 0x80e6bf, 0)
	rect(d, 24, 84, 504, 42, 12, 0x16161b)
	if !prefsOpen {
		card(d, 142, 240)
		label(d, "Configura Seanime", 42, 152, 206, 30, 2, ink, 0)
		label(d, "OpenAI Compatible   ·   Spanish", 235, 152, 275, 30, 1, purple, 2)
		rect(d, 42, 295, 468, 70, 10, 0x302843)
		rect(d, 42, 305, 4, 50, 2, 0xb699fb)
		label(d, "En Seanime, deja API Key en blanco", 60, 302, 440, 27, 2, 0xe7dbff, 0)
		label(d, "Pega la clave de Gemini solo aquí abajo, en el traductor.", 60, 329, 443, 25, 1, 0xccc3e1, 0)
		card(d, 399, 132)
		label(d, "Clave de Gemini", 42, 410, 191, 32, 2, ink, 0)
		rect(d, 42, 452, 318, 42, 9, 0x393745)
		rect(d, 43, 453, 316, 40, 8, well)
	} else {
		card(d, 142, 238)
		rect(d, 52, 224, 448, 1, 0, 0x2c2b34)
		rect(d, 52, 294, 448, 1, 0, 0x2c2b34)
		card(d, 395, 136)
		rect(d, 42, 458, 466, 1, 0, 0x302f39)
		label(d, fmt.Sprintf("Hoy · %d intentos desde esta app (hora del Pacífico)", daily(time.Now(), 0)), 42, 465, 468, 25, 1, purple, 0)
	}
	color := 0xffb880
	if strings.Contains(msg, "correctamente") || strings.Contains(msg, "lista") || strings.Contains(msg, "guardada") {
		color = 0x80e6bf
	} else if strings.Contains(msg, "Esperando") || strings.Contains(msg, "cola") {
		color = purple
	}
	rect(d, 43, 508, 7, 7, 4, color)
	label(d, msg, 59, 498, 455, 26, 0, color, 0)
	for i, v := range []int{local, remote, saved} {
		x := int32(24 + 168*i)
		if i > 0 {
			rect(d, x, 550, 1, 24, 0, 0x383741)
		}
		label(d, fmt.Sprintf("%d   %s", v, []string{"Solicitudes", "Llamadas a Gemini", "Líneas en caché"}[i]), x, 543, 168, 36, 0, muted, 1)
	}
	BitBlt(dc, 0, 0, 552, 590, d, 0, 0, SRCCOPY)
	SelectObject(d, old)
	DeleteObject(HGDIOBJ(b))
	DeleteDC(d)
	EndPaint(h, &ps)
}
