package main

import (
	"context"
	"fmt"
	. "github.com/lxn/win"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"os"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

const config = `Software\SeanimeTranslator`
const runPath = `Software\Microsoft\Windows\CurrentVersion\Run`
const app = "SeanimeTranslator"

var remember, hidden, startup bool

func protect(b []byte, encrypt bool) ([]byte, error) {
	if len(b) == 0 {
		return nil, fmt.Errorf("empty")
	}
	in := windows.DataBlob{Size: uint32(len(b)), Data: &b[0]}
	var out windows.DataBlob
	var e error
	if encrypt {
		e = windows.CryptProtectData(&in, nil, nil, 0, nil, 1, &out)
	} else {
		e = windows.CryptUnprotectData(&in, nil, nil, 0, nil, 1, &out)
	}
	runtime.KeepAlive(b)
	if e != nil {
		return nil, e
	}
	defer windows.LocalFree(windows.Handle(uintptr(unsafe.Pointer(out.Data))))
	data := unsafe.Slice(out.Data, int(out.Size))
	result := append([]byte(nil), data...)
	clear(data)
	return result, nil
}
func prefs() {
	if r, e := registry.OpenKey(registry.CURRENT_USER, config, registry.QUERY_VALUE); e == nil {
		defer r.Close()
		v, _, _ := r.GetIntegerValue("Hidden")
		hidden = v == 1
		if b, _, e := r.GetBinaryValue("Gemini"); e == nil {
			remember = true
			if plain, e := protect(b, false); e == nil {
				key = string(plain)
				clear(plain)
			} else {
				status = "No se pudo recuperar la clave guardada."
				hidden = false
			}
		}
	}
	if r, e := registry.OpenKey(registry.CURRENT_USER, runPath, registry.QUERY_VALUE); e == nil {
		defer r.Close()
		s, _, _ := r.GetStringValue(app)
		startup = s != ""
	}
}
func storeKey(s string) error {
	r, _, e := registry.CreateKey(registry.CURRENT_USER, config, registry.SET_VALUE)
	if e != nil {
		return e
	}
	defer r.Close()
	if s == "" {
		return r.DeleteValue("Gemini")
	}
	b, e := protect([]byte(s), true)
	if e != nil {
		return e
	}
	return r.SetBinaryValue("Gemini", b)
}
func change(id uint32) error {
	switch id {
	case 11:
		if remember {
			if e := storeKey(""); e != nil {
				return e
			}
			remember = false
			set("Clave eliminada de Windows. Activa hasta salir.")
			return nil
		}
		mu.Lock()
		s := key
		mu.Unlock()
		if s == "" {
			set("Pulsa Aplicar y probar antes de guardar la clave.")
			return nil
		}
		if e := storeKey(s); e != nil {
			return e
		}
		remember = true
		set("Clave guardada para tu usuario de Windows.")
	case 12:
		r, _, e := registry.CreateKey(registry.CURRENT_USER, runPath, registry.SET_VALUE)
		if e != nil {
			return e
		}
		defer r.Close()
		if startup {
			e = r.DeleteValue(app)
		} else {
			path, err := os.Executable()
			if err != nil {
				return err
			}
			e = r.SetStringValue(app, `"`+path+`"`)
		}
		if e != nil {
			return e
		}
		startup = !startup
	case 13:
		r, _, e := registry.CreateKey(registry.CURRENT_USER, config, registry.SET_VALUE)
		if e != nil {
			return e
		}
		defer r.Close()
		v := uint32(1)
		if hidden {
			v = 0
		}
		if e = r.SetDWordValue("Hidden", v); e != nil {
			return e
		}
		hidden = !hidden
	}
	return nil
}
func settings(h HWND, id uint32) {
	if id == 14 {
		if MessageBox(h, str("¿Borrar las traducciones de todas las versiones de esta app? Volver a traducir consume cuota."), str("Limpiar caché"), 0x124) == 6 {
			done := make(chan error, 1)
			select {
			case clears <- done:
				set("Limpieza en cola…")
				go func() {
					if <-done != nil {
						set("No se pudo limpiar toda la caché.")
					} else {
						set("Caché eliminada.")
					}
				}()
			default:
			}
		}
	} else if change(id) != nil {
		MessageBox(h, str("Windows no pudo guardar el cambio."), str("Preferencias"), 16)
	}
}
func applyKey(h HWND) {
	var b [512]uint16
	SendMessage(box, WM_GETTEXT, 512, uintptr(unsafe.Pointer(&b[0])))
	s := strings.TrimSpace(syscall.UTF16ToString(b[:]))
	clear(b[:])
	if s == "" {
		set("Pega la clave antes de aplicar.")
		return
	}
	if remember && storeKey(s) != nil {
		MessageBox(h, str("No se pudo actualizar la clave. Se mantiene la anterior."), str("Preferencias"), 16)
		return
	}
	mu.Lock()
	key = s
	mu.Unlock()
	go translate(context.Background(), []string{"Good morning!"}, true)
}
