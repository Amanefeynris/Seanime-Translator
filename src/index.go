package main

import (
	"errors"
	"strings"
	"sync/atomic"
)

var onlyCache atomic.Bool
var blocked = errors.New("Solo caché · Faltan líneas. Gemini está bloqueado.")

func keysFor(lines []string, i int) []string {
	clean := func(j int) string { return strings.Join(strings.Fields(lines[j]), " ") }
	s := clean(i)
	keys := []string{}
	if i > 0 {
		keys = append(keys, "prev\x00"+clean(i-1)+"\x00"+s)
	}
	if i+1 < len(lines) {
		keys = append(keys, "next\x00"+s+"\x00"+clean(i+1))
	}
	return append(keys, "line\x00"+s)
}
func indexLine(keys []string, v string) bool {
	ok := true
	for _, k := range keys {
		if lookup(k) == "" && !saveLine(k, v) {
			ok = false
		}
	}
	return ok
}
func cached(token string, keys []string) string {
	if v := lookup(token); v != "" {
		if !indexLine(keys, v) {
			set("No se pudo guardar el índice de caché.")
		}
		return v
	}
	for _, k := range keys {
		if v := lookup(k); v != "" {
			return v
		}
	}
	return ""
}
