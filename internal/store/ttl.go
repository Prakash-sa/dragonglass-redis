package store

import (
	"container/list"
	"sync"
	"time"
)

// TTLWheel is a coarse timing wheel for expirations.
type TTLWheel struct {
	db *DB
	mu sync.Mutex
	buckets []list.List
	tick time.Duration
	stop chan struct{}
}

func NewTTLWheel(db *DB) *TTLWheel {
	tw := &TTLWheel{
		db: db,
		buckets: make([]list.List, 256),
		tick: 250 * time.Millisecond,
		stop: make(chan struct{}),
	}
	go tw.run()
	return tw
}

type ttlEntry struct {
	key string
	exp int64
}

func (tw *TTLWheel) Schedule(key string, exp int64) {
	tw.mu.Lock()
	defer tw.mu.Unlock()
	idx := (exp / int64(tw.tick)) % int64(len(tw.buckets))
	tw.buckets[idx].PushBack(ttlEntry{key: key, exp: exp})
}

func (tw *TTLWheel) run() {
	ticker := time.NewTicker(tw.tick)
	defer ticker.Stop()
	for {
		select {
		case now := <-ticker.C:
			idx := (now.UnixNano() / int64(tw.tick)) % int64(len(tw.buckets))
			tw.mu.Lock()
			bucket := &tw.buckets[idx]
			var next list.List
			for e := bucket.Front(); e != nil; e = e.Next() {
				te := e.Value.(ttlEntry)
				if now.UnixNano() >= te.exp {
					_ = tw.db.Del(te.key)
				} else {
					next.PushBack(te)
				}
			}
			*bucket = next
			tw.mu.Unlock()
		case <-tw.stop:
			return
		}
	}
}

func (tw *TTLWheel) Stop() { close(tw.stop) }
