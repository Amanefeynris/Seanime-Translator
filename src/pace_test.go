package main

import (
	"context"
	"testing"
	"time"
)

func TestPace(t *testing.T) {
	serial.Lock()
	defer serial.Unlock()
	defer func() { lastAttempt = time.Time{} }()
	lastAttempt = time.Time{}
	start := time.Now()
	for i := 0; i < 2; i++ {
		if err := gate(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	if time.Since(start) < interval || interval*14 <= time.Minute {
		t.Fatal("unsafe spacing")
	}
	prev := lastAttempt
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if gate(ctx) == nil || lastAttempt != prev {
		t.Fatal("cancelled request consumed slot")
	}
}
