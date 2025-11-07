package cluster

import (
	"crypto/sha1"
	"encoding/binary"
	"sort"
)

type Node struct{ Addr string }
type point struct{ hash uint32; node Node }

type HashRing struct {
	points []point
	replicas int
}

func NewHashRing(nodes []Node, replicas int) *HashRing {
	hr := &HashRing{ replicas: replicas }
	for _, n := range nodes {
		for i := 0; i < replicas; i++ {
			h := sha1.Sum([]byte(n.Addr + "#" + itoa(i)))
			hr.points = append(hr.points, point{ hash: binary.BigEndian.Uint32(h[:4]), node: n })
		}
	}
	sort.Slice(hr.points, func(i, j int) bool { return hr.points[i].hash < hr.points[j].hash })
	return hr
}

func (hr *HashRing) GetNode(key string) Node {
	h := sha1.Sum([]byte(key))
	x := binary.BigEndian.Uint32(h[:4])
	i := sort.Search(len(hr.points), func(i int) bool { return hr.points[i].hash >= x })
	if i == len(hr.points) { i = 0 }
	return hr.points[i].node
}

func itoa(i int) string {
	b := [20]byte{}
	n := len(b)
	if i == 0 { return "0" }
	neg := false
	if i < 0 { neg = true; i = -i }
	for i > 0 {
		n--
		b[n] = byte('0' + i%10)
		i/=10
	}
	if neg { n--; b[n] = '-' }
	return string(b[n:])
}
