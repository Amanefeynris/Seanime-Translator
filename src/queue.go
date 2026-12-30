package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type answer struct {
	v []string
	e error
}
type job struct {
	ctx   context.Context
	lines []string
	done  chan answer
}

var jobs = make(chan job, 256)
var folder string
var savedLines = map[string]string{}
var limit string

func init() {
	if root, e := os.UserCacheDir(); e == nil {
		folder = filepath.Join(root, "SeanimeTranslator", "es-v2")
	}
	go worker()
}
func file(s string) string {
	return filepath.Join(folder, fmt.Sprintf("%x.json", sha256.Sum256([]byte(s))))
}
func lookup(s string) string {
	if v := savedLines[s]; v != "" {
		return v
	}
	var v string
	if folder != "" {
		if b, e := os.ReadFile(file(s)); e == nil && json.Unmarshal(b, &v) == nil {
			savedLines[s] = v
		}
	}
	return v
}
func saveLine(s, v string) bool {
	savedLines[s] = v
	if folder == "" || os.MkdirAll(folder, 0700) != nil {
		return false
	}
	b, _ := json.Marshal(v)
	return os.WriteFile(file(s), b, 0600) == nil
}
func enqueue(ctx context.Context, l []string) ([]string, error) {
	j := job{ctx, l, make(chan answer, 1)}
	select {
	case jobs <- j:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	select {
	case a := <-j.done:
		return a.v, a.e
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}
func worker() {
	for {
		var first job
		select {
		case done := <-clears:
			done <- clearCache()
			continue
		case first = <-jobs:
		}
		batch := []job{first}
		count := len(first.lines)
		timer := time.NewTimer(190 * time.Millisecond)
	collect:
		for count < 64 {
			select {
			case j := <-jobs:
				batch = append(batch, j)
				count += len(j.lines)
			case <-timer.C:
				break collect
			}
		}
		timer.Stop()
		pending := []job{}
		unique := []string{}
		seen := map[string]bool{}
		original := map[string]string{}
		indexes := map[string][]string{}
		reused := 0
		for _, j := range batch {
			if j.ctx.Err() != nil {
				continue
			}
			v := make([]string, len(j.lines))
			missing := false
			found := 0
			for i, s := range j.lines {
				token := cacheToken(j.lines, i)
				original[token] = s
				indexes[token] = keysFor(j.lines, i)
				s = token
				v[i] = cached(s, indexes[s])
				if v[i] != "" {
					found++
				}
				if v[i] == "" {
					missing = true
					if !seen[s] {
						unique = append(unique, s)
						seen[s] = true
					}
				}
			}
			if found > 0 {
				mu.Lock()
				hits += found
				mu.Unlock()
				reused += found
			}
			if missing {
				pending = append(pending, j)
			} else {
				j.done <- answer{v, nil}
			}
		}
		if len(pending) == 0 {
			if reused > 0 {
				set(fmt.Sprintf("Caché lista · %d líneas recuperadas sin usar Gemini", reused))
			}
			continue
		}
		var err error
		for len(unique) > 0 {
			n := min(64, len(unique))
			part := unique[:n]
			unique = unique[n:]
			ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
			lines := make([]string, len(part))
			for i, s := range part {
				lines[i] = original[s]
			}
			v, e := translate(ctx, lines, false)
			cancel()
			if e != nil {
				err = e
				break
			}
			ok := true
			for i, s := range part {
				if !saveLine(s, v[i]) || !indexLine(indexes[s], v[i]) {
					ok = false
				}
			}
			if !ok {
				set("Traducción lista. Caché solo en memoria.")
			}
		}
		for _, j := range pending {
			v := make([]string, len(j.lines))
			var e error
			for i, s := range j.lines {
				token := cacheToken(j.lines, i)
				original[token] = s
				indexes[token] = keysFor(j.lines, i)
				s = token
				v[i] = cached(s, indexes[s])
				if v[i] == "" {
					e = err
					if e == nil {
						e = errors.New("Traducción incompleta")
					}
				}
			}
			j.done <- answer{v, e}
		}
	}
}
func quota(raw json.RawMessage) error {
	s := strings.ToLower(string(raw))
	delay := time.Minute
	var info struct{ Details []struct{ RetryDelay string } }
	json.Unmarshal(raw, &info)
	for _, d := range info.Details {
		if t, e := time.ParseDuration(d.RetryDelay); e == nil && t > delay {
			delay = t
		}
	}
	limit = "Gemini 429 · Revisa la cuota en Google AI Studio."
	if strings.Contains(s, "perday") || strings.Contains(s, "per_day") {
		limit = "Gemini 429 · Cuota diaria. Revisa Google AI Studio."
	} else if strings.Contains(s, "perminute") || strings.Contains(s, "per_minute") {
		limit = "Gemini 429 · Límite por minuto. Reintenta más tarde."
	}
	pause = time.Now().Add(delay)
	return errors.New(limit)
}

var clears = make(chan chan error, 1)

func cacheToken(lines []string, i int) string {
	b, _ := json.Marshal(lines)
	return fmt.Sprintf("%x/%d", sha256.Sum256(b), i)
}
func clearCache() error {
	savedLines = map[string]string{}
	mu.Lock()
	cache = map[string][]string{}
	mu.Unlock()
	if folder == "" {
		return nil
	}
	dirs := []string{folder}
	if filepath.Base(folder) == "es-v2" {
		dirs = append(dirs, filepath.Join(filepath.Dir(folder), "es-v1"))
	}
	for _, dir := range dirs {
		entries, e := os.ReadDir(dir)
		if os.IsNotExist(e) {
			continue
		}
		if e != nil {
			return e
		}
		for _, f := range entries {
			n := f.Name()
			if f.IsDir() || len(n) != 69 || !strings.HasSuffix(n, ".json") || strings.Trim(n[:64], "0123456789abcdef") != "" {
				continue
			}
			if e = os.Remove(filepath.Join(dir, n)); e != nil {
				return e
			}
		}
	}
	return nil
}
