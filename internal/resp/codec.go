package resp

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
)

// Minimal RESP encoder/decoder (RESP2-ish)

var ErrProtocol = errors.New("resp: protocol error")

func WriteSimpleString(w *bufio.Writer, s string) error {
	if _, err := w.WriteString("+" + s + "\r\n"); err != nil { return err }
	return w.Flush()
}

func WriteBulkString(w *bufio.Writer, s []byte) error {
	if _, err := fmt.Fprintf(w, "$%d\r\n", len(s)); err != nil { return err }
	if _, err := w.Write(s); err != nil { return err }
	if _, err := w.WriteString("\r\n"); err != nil { return err }
	return w.Flush()
}

func WriteInteger(w *bufio.Writer, n int64) error {
	if _, err := fmt.Fprintf(w, ":%d\r\n", n); err != nil { return err }
	return w.Flush()
}

func WriteArray(w *bufio.Writer, arr [][]byte) error {
	if _, err := fmt.Fprintf(w, "*%d\r\n", len(arr)); err != nil { return err }
	for _, b := range arr {
		if err := WriteBulkString(w, b); err != nil { return err }
	}
	return nil
}

func WriteError(w *bufio.Writer, msg string) error {
	if _, err := w.WriteString("-ERR " + msg + "\r\n"); err != nil { return err }
	return w.Flush()
}

func ReadArray(r *bufio.Reader) ([][]byte, error) {
	line, err := r.ReadBytes('\n')
	if err != nil { return nil, err }
	if len(line) == 0 || line[0] != '*' { return nil, ErrProtocol }
	n := 0
	if _, err := fmt.Sscanf(string(bytes.TrimSpace(line[1:])), "%d", &n); err != nil {
		return nil, ErrProtocol
	}
	res := make([][]byte, 0, n)
	for i := 0; i < n; i++ {
		b, err := ReadBulkString(r)
		if err != nil { return nil, err }
		res = append(res, b)
	}
	return res, nil
}

func ReadBulkString(r *bufio.Reader) ([]byte, error) {
	line, err := r.ReadBytes('\n')
	if err != nil { return nil, err }
	if len(line) == 0 || line[0] != '$' { return nil, ErrProtocol }
	var ln int
	if _, err := fmt.Sscanf(string(bytes.TrimSpace(line[1:])), "%d", &ln); err != nil {
		return nil, ErrProtocol
	}
	buf := make([]byte, ln+2)
	if _, err := io.ReadFull(r, buf); err != nil { return nil, err }
	return buf[:ln], nil
}
