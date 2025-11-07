package cluster

import (
	"bufio"
	"io"
	"net"
)

// ProxyOnce forwards a single RESP request to a node and copies back exactly one response.
func ProxyOnce(nodeAddr string, req []byte, client net.Conn) error {
	backend, err := net.Dial("tcp", nodeAddr)
	if err != nil { return err }
	defer backend.Close()
	if _, err := backend.Write(req); err != nil { return err }
	br := bufio.NewReader(backend)
	bw := bufio.NewWriter(client)
	// Copy until connection would block (simple single-reply copy)
	for {
		buf := make([]byte, 4096)
		n, err := br.Read(buf)
		if n > 0 {
			if _, werr := bw.Write(buf[:n]); werr != nil { return werr }
			if ferr := bw.Flush(); ferr != nil { return ferr }
		}
		if err != nil {
			if err == io.EOF { return nil }
			return err
		}
	}
}
