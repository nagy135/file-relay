package main

import (
	"errors"
	"io"
	"sync/atomic"
)

// Charge even empty uploads for their directory and metadata. One process
// owns the data volume, including temporary files and expiry cleanup.
const (
	storageLimit int64 = 5_000_000_000
	fileOverhead int64 = 16 << 10
)

var errQuota = errors.New("relay storage quota reached")

type storageQuota struct {
	used atomic.Int64
}

func (q *storageQuota) reserve(n int64) bool {
	for {
		used := q.used.Load()
		if n > storageLimit-used {
			return false
		}
		if q.used.CompareAndSwap(used, used+n) {
			return true
		}
	}
}

// Reserve before each write so concurrent uploads cannot overrun the cap.
type quotaWriter struct {
	dst   io.Writer
	quota *storageQuota
}

func (w quotaWriter) Write(p []byte) (int, error) {
	if !w.quota.reserve(int64(len(p))) {
		return 0, errQuota
	}
	n, err := w.dst.Write(p)
	w.quota.used.Add(-int64(len(p) - n))
	return n, err
}
