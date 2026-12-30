package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
	_ "time/tzdata"
)

var pacific, _ = time.LoadLocation("America/Los_Angeles")
var counterLock sync.Mutex
var statsPath string
var date string
var attempts int

func init() {
	if root, e := os.UserCacheDir(); e == nil {
		statsPath = filepath.Join(root, "SeanimeTranslator", "usage.txt")
	}
}
func daily(now time.Time, inc int) int {
	counterLock.Lock()
	defer counterLock.Unlock()
	today := now.In(pacific).Format("2006-01-02")
	if date != today {
		date = today
		attempts = 0
		if b, e := os.ReadFile(statsPath); e == nil {
			var d string
			var n int
			if _, e = fmt.Sscan(string(b), &d, &n); e == nil && d == date {
				attempts = n
			}
		}
	}
	if inc != 0 {
		attempts += inc
		if statsPath != "" {
			os.MkdirAll(filepath.Dir(statsPath), 0700)
			os.WriteFile(statsPath, []byte(fmt.Sprint(date, " ", attempts)), 0600)
		}
	}
	return attempts
}
