package main

import (
	"flag"
	"fmt"
	"strings"

	"github.com/example/dragonglass-redis/pkg/client"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:6380", "addr")
	cmd := flag.String("cmd", "PING", "command")
	key := flag.String("key", "", "key (for routing in hashring client demo)")
	flag.Parse()

	args := strings.Fields(*cmd)
	if *key == "" {
		c := client.New(*addr)
		res, err := c.Do(args...)
		fmt.Println(res, err)
		return
	}
	hc := client.NewHashRingClient([]string{*addr})
	res, err := hc.Do(*key, args...)
	fmt.Println(res, err)
}
