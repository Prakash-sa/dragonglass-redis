package client

import (
	"crypto/sha1"
	"encoding/binary"
)

type HashRingClient struct {
	nodes []string
}

func NewHashRingClient(nodes []string) *HashRingClient { return &HashRingClient{ nodes: nodes } }

func (hc *HashRingClient) pick(key string) string {
	h := sha1.Sum([]byte(key))
	idx := int(binary.BigEndian.Uint32(h[:4])) % len(hc.nodes)
	return hc.nodes[idx]
}

func (hc *HashRingClient) Do(key string, args ...string) (string, error) {
	node := hc.pick(key)
	c := New(node)
	return c.Do(args...)
}
