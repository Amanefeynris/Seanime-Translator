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

func TestBridge(t *testing.T) {
	hits = 0
	cache = map[string][]string{}
	calls = 0
	folder = t.TempDir()
	statsPath = folder + "/usage.txt"
	savedLines = map[string]string{}
	key = "fake"
	n := 0
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n++
		if r.Header.Get("x-goog-api-key") != "fake" {
			t.Error("key")
		}
		if n > 1 {
			w.WriteHeader(429)
			return
		}
		fmt.Fprint(w, `{"candidates":[{"content":{"parts":[{"text":"[\"Hola\"]"}]}}]}`)
	}))
	defer s.Close()
	endpoint = s.URL
	for i, v := range []string{"Hi", "Hi", "Other"} {
		body := fmt.Sprintf(`{"messages":[{"role":"user","content":"{\"request_id\":\"id%d\",\"items\":[{\"id\":0,\"text\":\"%s\"}]}"}]}`, i, v)
		r := httptest.NewRequest("POST", "http://"+addr+"/v1/chat/completions", strings.NewReader(body))
		w := httptest.NewRecorder()
		handler(w, r)
		if i < 2 && (!strings.Contains(w.Body.String(), "Hola") || !strings.Contains(w.Body.String(), fmt.Sprint("id", i))) {
			t.Fatal(w.Body.String())
		}
		if i == 2 && (w.Code != 502 || !strings.Contains(status, "429")) {
			t.Fatal(status)
		}
	}
	if n != 2 || hits != 1 {
		t.Fatal(n, hits)
	}
}
func TestGrouping(t *testing.T) {
	folder = t.TempDir()
	statsPath = folder + "/usage.txt"
	savedLines = map[string]string{}
	cache = map[string][]string{}
	key = "fake"
	pause = time.Time{}
	calls = 0
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"candidates":[{"content":{"parts":[{"text":"[\"Uno\",\"Dos\",\"Una\"]"}]}}]}`)
	}))
	defer s.Close()
	endpoint = s.URL
	a := job{context.Background(), []string{"One"}, make(chan answer, 1)}
	b := job{context.Background(), []string{"Two", "One"}, make(chan answer, 1)}
	jobs <- a
	jobs <- b
	if x, y := <-a.done, <-b.done; x.e != nil || y.e != nil || x.v[0] != "Uno" || y.v[0] != "Dos" || calls != 1 {
		t.Fatal(x, y, calls)
	}
	savedLines = map[string]string{}
	cache = map[string][]string{}
	pause = time.Now().Add(time.Hour)
	v, e := enqueue(context.Background(), []string{"Two", "One"})
	if e != nil || v[1] != "Una" || calls != 1 {
		t.Fatal(v, e, calls)
	}
	pause = time.Time{}
}
func TestDaily(t *testing.T) {
	statsPath = t.TempDir() + "/usage.txt"
	date = ""
	now := time.Date(2026, 1, 1, 23, 59, 0, 0, pacific)
	if daily(now, 1) != 1 {
		t.Fatal("count")
	}
	date = ""
	if daily(now, 0) != 1 || daily(now.Add(time.Minute), 0) != 0 {
		t.Fatal("rollover")
	}
}
func TestCleanup(t *testing.T) {
	folder = t.TempDir()
	saveLine("x", "y")
	if e := clearCache(); e != nil || lookup("x") != "" {
		t.Fatal("cleanup", e)
	}
}
