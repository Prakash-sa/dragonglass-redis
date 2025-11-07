package resp

import (
	"bufio"
	"fmt"
	"net"
	"runtime"
	"strings"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"
	"net/http"
	_ "net/http/pprof"

	"github.com/example/dragonglass-redis/internal/store"
	"github.com/example/dragonglass-redis/internal/persist"
	"github.com/example/dragonglass-redis/internal/replication"
)

type Server struct {
	Addr   string
	DB     *store.DB
	AOF    *persist.AOF
	Repl   *replication.Manager
	Log    *zap.Logger
}

var (
	opsTotal = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "dragonglass_ops_total",
		Help: "Total RESP operations",
	}, []string{"cmd"})
	opsErrors = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "dragonglass_ops_errors_total",
		Help: "Total RESP errors",
	}, []string{"cmd"})
)

func init() {
	prometheus.MustRegister(opsTotal, opsErrors, prometheus.NewGoCollector(), prometheus.NewProcessCollector(prometheus.ProcessCollectorOpts{}))
}

func (s *Server) StartHTTP(addr string) {
	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.Handler())
	mux.HandleFunc("/info", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "dragonglass redis\nGOMAXPROCS=%d\n", runtime.GOMAXPROCS(0))
	})
	// pprof
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "ok")
	})
	go func() {
		s.Log.Info("http listening", zap.String("addr", addr))
		_ = http.ListenAndServe(addr, mux)
	}()
}

func (s *Server) ListenAndServe() error {
	ln, err := net.Listen("tcp", s.Addr)
	if err != nil { return err }
	s.Log.Info("resp listening", zap.String("addr", s.Addr))
	for {
		conn, err := ln.Accept()
		if err != nil {
			s.Log.Warn("accept", zap.Error(err))
			continue
		}
		go s.handle(conn)
	}
}

func (s *Server) handle(c net.Conn) {
	defer c.Close()
	r := bufio.NewReader(c)
	w := bufio.NewWriter(c)
	for {
		arr, err := ReadArray(r)
		if err != nil {
			_ = WriteError(w, "parse error")
			return
		}
		if len(arr) == 0 { continue }
		cmd := strings.ToUpper(string(arr[0]))
		opsTotal.WithLabelValues(cmd).Inc()
		start := time.Now()
		switch cmd {
		case "PING":
			_ = WriteSimpleString(w, "PONG")
		case "SET":
			HandleSET(w, s, arr)
		case "GET":
			HandleGET(w, s, arr)
		case "DEL":
			HandleDEL(w, s, arr)
		case "INCR":
			HandleINCR(w, s, arr)
		case "MGET":
			HandleMGET(w, s, arr)
		case "EXPIRE":
			HandleEXPIRE(w, s, arr)
		case "PERSIST":
			HandlePERSIST(w, s, arr)
		case "INFO":
			HandleINFO(w, s, arr)
		case "REPLCONF":
			HandleREPLCONF(w, s, arr)
		case "FLUSHALL":
			HandleFLUSHALL(w, s, arr)
		default:
			opsErrors.WithLabelValues(cmd).Inc()
			_ = WriteError(w, "unknown command")
		}
		_ = start
	}
}
