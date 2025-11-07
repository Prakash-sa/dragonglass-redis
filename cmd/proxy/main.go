package main

import (
	"bufio"
	"flag"
	"fmt"
	"net"
	"strings"

	"github.com/example/dragonglass-redis/internal/cluster"
)

func main() {
	backends := flag.String("backends", "127.0.0.1:6380", "comma-separated backend addrs")
	listen := flag.String("listen", ":6379", "listen addr")
	flag.Parse()
	nodes := []cluster.Node{}
	for _, b := range strings.Split(*backends, ",") { nodes = append(nodes, cluster.Node{ Addr: b }) }
	ring := cluster.NewHashRing(nodes, 100)
	ln, err := net.Listen("tcp", *listen)
	if err != nil { panic(err) }
	for {
		c, err := ln.Accept()
		if err != nil { continue }
		go func(c net.Conn) {
			defer c.Close()
			r := bufio.NewReader(c)
			req, err := r.ReadBytes('\n')
			if err != nil { return }
			key := extractKey(req)
			node := ring.GetNode(key)
			_ = cluster.ProxyOnce(node.Addr, req, c)
		}(c)
	}
}

func extractKey(firstLine []byte) string {
	// naive: key often appears as next bulk string length then content; for demo return constant unless parsed fully
	return fmt.Sprintf("%x", firstLine)
}
