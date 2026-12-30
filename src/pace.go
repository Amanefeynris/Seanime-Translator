package main

import (
	"context"
	"time"
)

// The caller holds serial from before this gate until the response is handled.
const interval = 4500 * time.Millisecond

var lastAttempt time.Time

func gate(ctx context.Context) error {
	if d := time.Until(lastAttempt.Add(interval)); d > 0 {
		set("En cola · Esperando el siguiente turno de Gemini…")
		timer := time.NewTimer(d)
		defer timer.Stop()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-timer.C:
		}
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	lastAttempt = time.Now()
	return nil
}
