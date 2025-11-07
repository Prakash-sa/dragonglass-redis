package resp

import (
	"bufio"
	"bytes"
	"fmt"
	"strconv"
	"strings"
	"time"

	"go.uber.org/zap"

	"github.com/example/dragonglass-redis/internal/store"
)

func HandleSET(w *bufio.Writer, s *Server, arr [][]byte) {
	if len(arr) < 3 {
		_ = WriteError(w, "wrong number of args")
		return
	}
	key := string(arr[1])
	val := arr[2]
	// options
	var ttl time.Duration
	for i := 3; i < len(arr); i++ {
		opt := strings.ToUpper(string(arr[i]))
		if opt == "EX" && i+1 < len(arr) {
			sec, _ := strconv.Atoi(string(arr[i+1]))
			ttl = time.Duration(sec) * time.Second
			i++
		} else if opt == "PX" && i+1 < len(arr) {
			ms, _ := strconv.Atoi(string(arr[i+1]))
			ttl = time.Duration(ms) * time.Millisecond
			i++
		}
	}
	s.DB.Set(key, val, ttl)
	if s.AOF != nil {
		s.AOF.Append(fmt.Sprintf("*%d\r\n$3\r\nSET\r\n$%d\r\n%s\r\n$%d\r\n%s\r\n", 3, len(key), key, len(val), val))
	}
	_ = WriteSimpleString(w, "OK")
}

func HandleGET(w *bufio.Writer, s *Server, arr [][]byte) {
	if len(arr) != 2 {
		_ = WriteError(w, "wrong number of args")
		return
	}
	key := string(arr[1])
	if b, ok := s.DB.Get(key); ok {
		_ = WriteBulkString(w, b)
		return
	}
	_ = WriteBulkString(w, []byte{})
}

func HandleDEL(w *bufio.Writer, s *Server, arr [][]byte) {
	if len(arr) < 2 {
		_ = WriteError(w, "wrong number of args")
		return
	}
	cnt := 0
	for i := 1; i < len(arr); i++ {
		if s.DB.Del(string(arr[i])) {
			cnt++
		}
	}
	if s.AOF != nil {
		var buf bytes.Buffer
		fmt.Fprintf(&buf, "*%d\r\n$3\r\nDEL\r\n", len(arr))
		for i := 1; i < len(arr); i++ {
			fmt.Fprintf(&buf, "$%d\r\n%s\r\n", len(arr[i]), arr[i])
		}
		s.AOF.Append(buf.String())
	}
	_ = WriteInteger(w, int64(cnt))
}

func HandleINCR(w *bufio.Writer, s *Server, arr [][]byte) {
	if len(arr) != 2 {
		_ = WriteError(w, "wrong number of args")
		return
	}
	key := string(arr[1])
	n, err := s.DB.Incr(key)
	if err != nil {
		_ = WriteError(w, "integer value expected")
		return
	}
	if s.AOF != nil {
		s.AOF.Append(fmt.Sprintf("*2\r\n$4\r\nINCR\r\n$%d\r\n%s\r\n", len(key), key))
	}
	_ = WriteInteger(w, int64(n))
}

func HandleMGET(w *bufio.Writer, s *Server, arr [][]byte) {
	if len(arr) < 2 {
		_ = WriteError(w, "wrong number of args")
		return
	}
	vals := make([][]byte, 0, len(arr)-1)
	for i := 1; i < len(arr); i++ {
		if b, ok := s.DB.Get(string(arr[i])); ok {
			vals = append(vals, b)
		} else {
			vals = append(vals, []byte{})
		}
	}
	_ = WriteArray(w, vals)
}

func HandleEXPIRE(w *bufio.Writer, s *Server, arr [][]byte) {
	if len(arr) != 3 {
		_ = WriteError(w, "wrong number of args")
		return
	}
	key := string(arr[1])
	sec, _ := strconv.Atoi(string(arr[2]))
	ok := s.DB.Expire(key, time.Duration(sec)*time.Second)
	if ok && s.AOF != nil {
		s.AOF.Append(fmt.Sprintf("*3\r\n$6\r\nEXPIRE\r\n$%d\r\n%s\r\n$%d\r\n%s\r\n", len(key), key, len(arr[2]), arr[2]))
	}
	if ok {
		_ = WriteInteger(w, 1)
	} else {
		_ = WriteInteger(w, 0)
	}
}

func HandlePERSIST(w *bufio.Writer, s *Server, arr [][]byte) {
	if len(arr) != 2 {
		_ = WriteError(w, "wrong number of args")
		return
	}
	key := string(arr[1])
	ok := s.DB.Persist(key)
	if ok && s.AOF != nil {
		s.AOF.Append(fmt.Sprintf("*2\r\n$7\r\nPERSIST\r\n$%d\r\n%s\r\n", len(key), key))
	}
	if ok {
		_ = WriteInteger(w, 1)
	} else {
		_ = WriteInteger(w, 0)
	}
}

func HandleINFO(w *bufio.Writer, s *Server, arr [][]byte) {
	_ = WriteBulkString(w, []byte(fmt.Sprintf("role:%s\r\nkeys:%d", s.Repl.Role(), s.DB.Len())))
}

func HandleREPLCONF(w *bufio.Writer, s *Server, arr [][]byte) {
	// REPLCONF FOLLOW host:port | STATUS
	if len(arr) == 2 && strings.ToUpper(string(arr[1])) == "STATUS" {
		_ = WriteBulkString(w, []byte(s.Repl.Status()))
		return
	}
	if len(arr) != 3 || strings.ToUpper(string(arr[1])) != "FOLLOW" {
		_ = WriteError(w, "usage: REPLCONF FOLLOW host:port")
		return
	}
	target := string(arr[2])
	s.Repl.Follow(target)
	_ = WriteSimpleString(w, "OK")
}

func HandleFLUSHALL(w *bufio.Writer, s *Server, arr [][]byte) {
	if !s.DB.AllowFlushAll() {
		_ = WriteError(w, "disabled by config")
		return
	}
	s.DB.FlushAll()
	if s.AOF != nil {
		s.AOF.Append("*1\r\n$8\r\nFLUSHALL\r\n")
	}
	_ = WriteSimpleString(w, "OK")
}

var _ = store.DB{}
var _ = zap.L()
