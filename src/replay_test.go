package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestReplay(t *testing.T) {
	folder = t.TempDir()
	statsPath = folder + "/usage.txt"
	savedLines = map[string]string{}
	cache = map[string][]string{}
	key = "fake"
	pause = time.Time{}
	calls = 0
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"candidates":[{"content":{"parts":[{"text":"[\"Hola\",\"Adiós\",\"Un momento\"]"}]}}]}`)
	}))
	defer s.Close()
	endpoint = s.URL
	_, e := enqueue(context.Background(), []string{"Hello", "Bye", "One moment"})
	if e != nil {
		t.Fatal(e)
	}
	savedLines = map[string]string{}
	cache = map[string][]string{}
	key = ""
	for _, lines := range [][]string{{"Bye", "Hello"}, {"One  moment"}} {
		v, e := enqueue(context.Background(), lines)
		if e != nil || calls != 1 || !strings.Contains("Adiós Un momento", v[0]) {
			t.Fatal(lines, v, e, calls)
		}
	}
}
func TestOldAndOffline(t *testing.T) {
	folder = t.TempDir()
	statsPath = folder + "/usage.txt"
	savedLines = map[string]string{}
	cache = map[string][]string{}
	calls = 0
	key = "fake"
	pause = time.Time{}
	onlyCache.Store(true)
	defer onlyCache.Store(false)
	l := []string{"Hey", "Goodbye"}
	for i, s := range []string{"Hola", "Adiós"} {
		saveLine(cacheToken(l, i), s)
	}
	savedLines = map[string]string{}
	if _, e := enqueue(context.Background(), l); e != nil {
		t.Fatal(e)
	}
	savedLines = map[string]string{}
	if v, e := enqueue(context.Background(), []string{"Goodbye"}); e != nil || v[0] != "Adiós" {
		t.Fatal(e, v)
	}
	if _, e := enqueue(context.Background(), []string{"New"}); e != blocked || calls != 0 {
		t.Fatal(e, calls)
	}
	if _, e := translate(context.Background(), []string{"Test"}, true); e != blocked || calls != 0 {
		t.Fatal(e, calls)
	}
}
