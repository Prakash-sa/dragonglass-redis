package replication

import (
	"bufio"
	"fmt"
	"net"
	"sync"
	"time"
)

type Manager struct {
	role string // leader|follower
	mu sync.RWMutex
	target string
	status string
}

func New(role string) *Manager { return &Manager{ role: role } }

func (m *Manager) Role() string { m.mu.RLock(); defer m.mu.RUnlock(); return m.role }
func (m *Manager) Status() string { m.mu.RLock(); defer m.mu.RUnlock(); return m.status }

func (m *Manager) Follow(target string) {
	m.mu.Lock(); m.role = "follower"; m.target = target; m.mu.Unlock()
	go m.runFollower()
}

func (m *Manager) runFollower() {
	for {
		conn, err := net.DialTimeout("tcp", m.target, 2*time.Second)
		if err != nil { time.Sleep(1*time.Second); continue }
		w := bufio.NewWriter(conn); r := bufio.NewReader(conn)
		// announce as follower; for demo, just PING loop to keepalive
		fmt.Fprintf(w, "*1\r\n$4\r\nPING\r\n")
		w.Flush()
		// In a complete implementation, we'd request AOF stream then apply.
		// Here we just keep the connection and rely on AOF copy via shared volume or external sync.
		for {
			_, err := r.ReadByte()
			if err != nil { conn.Close(); break }
			m.mu.Lock(); m.status = "connected"
			m.mu.Unlock()
		}
	}
}
