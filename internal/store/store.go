package store

import (
	"fmt"
	"hash/fnv"
	"sync"
	"time"
)

type item struct {
	val []byte
	exp int64 // unix nano, 0 = no expire
}

type shard struct {
	mu sync.RWMutex
	m  map[string]*item
}

type DB struct {
	shards        []shard
	nshards       uint32
	allowFlushAll bool
	ttl           *TTLWheel
}

func New(n int, allowFlushAll bool) *DB {
	if n <= 0 {
		n = 64
	}
	db := &DB{shards: make([]shard, n), nshards: uint32(n), allowFlushAll: allowFlushAll}
	for i := range db.shards {
		db.shards[i].m = make(map[string]*item)
	}
	db.ttl = NewTTLWheel(db)
	return db
}

func (db *DB) shardFor(key string) *shard {
	h := fnv.New32a()
	h.Write([]byte(key))
	return &db.shards[h.Sum32()%db.nshards]
}

func (db *DB) Set(key string, val []byte, ttl time.Duration) {
	s := db.shardFor(key)
	s.mu.Lock()
	defer s.mu.Unlock()
	it := &item{val: append([]byte(nil), val...), exp: 0}
	if ttl > 0 {
		it.exp = time.Now().Add(ttl).UnixNano()
		db.ttl.Schedule(key, it.exp)
	}
	s.m[key] = it
}

func (db *DB) Get(key string) ([]byte, bool) {
	s := db.shardFor(key)
	s.mu.RLock()
	it, ok := s.m[key]
	s.mu.RUnlock()
	if !ok {
		return nil, false
	}
	if it.exp > 0 && time.Now().UnixNano() >= it.exp {
		db.Del(key)
		return nil, false
	}
	return append([]byte(nil), it.val...), true
}

func (db *DB) Del(key string) bool {
	s := db.shardFor(key)
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.m[key]; ok {
		delete(s.m, key)
		return true
	}
	return false
}

func (db *DB) Incr(key string) (int64, error) {
	s := db.shardFor(key)
	s.mu.Lock()
	defer s.mu.Unlock()
	it, ok := s.m[key]
	if !ok {
		it = &item{val: []byte("0")}
		s.m[key] = it
	}
	var n int64
	_, err := fmtSscan(string(it.val), &n)
	if err != nil {
		return 0, err
	}
	n++
	it.val = []byte(fmtSprintf("%d", n))
	return n, nil
}

func (db *DB) Expire(key string, d time.Duration) bool {
	s := db.shardFor(key)
	s.mu.Lock()
	defer s.mu.Unlock()
	it, ok := s.m[key]
	if !ok {
		return false
	}
	it.exp = time.Now().Add(d).UnixNano()
	db.ttl.Schedule(key, it.exp)
	return true
}

func (db *DB) Persist(key string) bool {
	s := db.shardFor(key)
	s.mu.Lock()
	defer s.mu.Unlock()
	it, ok := s.m[key]
	if !ok {
		return false
	}
	it.exp = 0
	return true
}

func (db *DB) Len() int {
	cnt := 0
	for i := range db.shards {
		db.shards[i].mu.RLock()
		cnt += len(db.shards[i].m)
		db.shards[i].mu.RUnlock()
	}
	return cnt
}

// Range executes fn for every key/value stored in the DB.
// Calls are protected by shard read locks, so fn must avoid calling
// back into DB mutating methods to prevent deadlocks.
func (db *DB) Range(fn func(key string, val []byte, exp int64)) {
	if fn == nil {
		return
	}
	for i := range db.shards {
		sh := &db.shards[i]
		sh.mu.RLock()
		for k, it := range sh.m {
			fn(k, it.val, it.exp)
		}
		sh.mu.RUnlock()
	}
}

func (db *DB) FlushAll() {
	for i := range db.shards {
		db.shards[i].mu.Lock()
		db.shards[i].m = make(map[string]*item)
		db.shards[i].mu.Unlock()
	}
}

func (db *DB) AllowFlushAll() bool { return db.allowFlushAll }

// lightweight fmt helpers to avoid bringing fmt to hot path unnecessarily
func fmtSscan(s string, p *int64) (int, error) {
	var n int
	_, err := fmtSscanf(s, "%d", p)
	return n, err
}
func fmtSprintf(f string, n int64) string { return fmtSprintfImpl(f, n) }

// indirections to keep import locality
//
//go:noinline
func fmtSscanf(s, f string, p *int64) (int, error) { return fmt.Sscanf(s, f, p) }

//go:noinline
func fmtSprintfImpl(f string, n int64) string { return fmt.Sprintf(f, n) }
