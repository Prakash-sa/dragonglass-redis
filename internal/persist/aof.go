package persist

import (
	"os"
	"sync"
	"time"
	"path/filepath"
)

type AOF struct {
	mu sync.Mutex
	f *os.File
	fsyncEvery time.Duration
}

func OpenAOF(dir string, fsyncEvery time.Duration) (*AOF, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil { return nil, err }
	f, err := os.OpenFile(filepath.Join(dir, "appendonly.aof"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil { return nil, err }
	a := &AOF{ f: f, fsyncEvery: fsyncEvery }
	if fsyncEvery > 0 {
		go func() {
			t := time.NewTicker(fsyncEvery)
			defer t.Stop()
			for range t.C {
				a.mu.Lock()
				_ = a.f.Sync()
				a.mu.Unlock()
			}
		}()
	}
	return a, nil
}

func (a *AOF) Append(s string) {
	a.mu.Lock(); defer a.mu.Unlock()
	_, _ = a.f.WriteString(s)
}

func (a *AOF) Close() error { return a.f.Close() }
