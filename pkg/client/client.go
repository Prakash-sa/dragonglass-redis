package client

import (
	"bufio"
	"fmt"
	"net"
)

type Client struct {
	addr string
}

func New(addr string) *Client { return &Client{ addr: addr } }

func (c *Client) Do(args ...string) (string, error) {
	conn, err := net.Dial("tcp", c.addr)
	if err != nil { return "", err }
	defer conn.Close()
	w := bufio.NewWriter(conn)
	req := fmt.Sprintf("*%d\r\n", len(args))
	for _, a := range args {
		req += fmt.Sprintf("$%d\r\n%s\r\n", len(a), a)
	}
	if _, err := w.WriteString(req); err != nil { return "", err }
	if err := w.Flush(); err != nil { return "", err }
	r := bufio.NewReader(conn)
	b, err := r.ReadBytes('\n')
	if err != nil { return "", err }
	return string(b), nil
}
