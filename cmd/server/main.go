package main

import (
	"flag"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"

	"github.com/example/dragonglass-redis/internal/config"
	"github.com/example/dragonglass-redis/internal/resp"
	"github.com/example/dragonglass-redis/internal/store"
	"github.com/example/dragonglass-redis/internal/persist"
	"github.com/example/dragonglass-redis/internal/replication"
)

func main() {
	cfgPath := flag.String("config", "configs/example.yaml", "config file")
	flag.Parse()

	log, _ := zap.NewProduction()
	defer log.Sync()

	cfg, err := config.Load(*cfgPath)
	if err != nil { log.Fatal("load config", zap.Error(err)) }

	db := store.New(256, cfg.Safety.AllowFlushAll)

	var aof *persist.AOF
	if cfg.AOF.Enabled {
		aof, err = persist.OpenAOF(cfg.DataDir, time.Duration(cfg.AOF.FsyncMS)*time.Millisecond)
		if err != nil { log.Fatal("aof", zap.Error(err)) }
		defer aof.Close()
	}

	repl := replication.New(cfg.Node.Role)

	srv := &resp.Server{
		Addr: cfg.TCP.Addr,
		DB: db,
		AOF: aof,
		Repl: repl,
		Log: log,
	}
	srv.StartHTTP(cfg.HTTP.Addr)

	go func() {
		if err := srv.ListenAndServe(); err != nil {
			log.Fatal("resp", zap.Error(err))
		}
	}()

	if cfg.Replication.Follow != "" && cfg.Node.Role == "follower" {
		repl.Follow(cfg.Replication.Follow)
	}

	// wait signals
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)
	<-ch
	log.Info("shutting down")
}
