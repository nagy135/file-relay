package main

import (
	"sync"
	"testing"
	"time"
)

func TestQuotaLifecycle(t *testing.T) {
	a := testRelay(t)
	a.quota.used.Store(storageLimit - fileOverhead - 4)
	for _, tc := range []struct {
		body   string
		status int
	}{
		{"12345", 507}, {"1234", 201}, {"", 507},
	} {
		if w, _ := uploadFile(t, a, "file.txt", tc.body); w.Code != tc.status {
			t.Fatalf("size %d: %d", len(tc.body), w.Code)
		}
	}
	if err := a.prepareStorage(); err != nil {
		t.Fatal(err)
	}
	if got := a.quota.used.Load(); got != fileOverhead+4 {
		t.Fatalf("restart usage %d", got)
	}
	start := a.now()
	a.now = func() time.Time { return start.Add(defaultRetention) }
	a.cleanup()
	if got := a.quota.used.Load(); got != 0 {
		t.Fatalf("cleanup usage %d", got)
	}
}
func TestConcurrentReservations(t *testing.T) {
	var q storageQuota
	q.used.Store(storageLimit - 1)
	var group sync.WaitGroup
	wins := make(chan bool, 10)
	for range 10 {
		group.Go(func() {
			if q.reserve(1) {
				wins <- true
			}
		})
	}
	group.Wait()
	if len(wins) != 1 {
		t.Errorf("%d reservations succeeded", len(wins))
	}
}
