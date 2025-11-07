package config

import (
	"os"
	"time"
	"gopkg.in/yaml.v3"
)

type Config struct {
	Node struct {
		Role string `yaml:"role"` // leader|follower
		ID   string `yaml:"id"`
	} `yaml:"node"`
	TCP struct {
		Addr string `yaml:"addr"`
	} `yaml:"tcp"`
	HTTP struct {
		Addr string `yaml:"addr"`
	} `yaml:"http"`
	DataDir string `yaml:"data_dir"`
	AOF struct {
		Enabled       bool  `yaml:"enabled"`
		FsyncMS       int   `yaml:"fsync_ms"`
		RewriteMinMB  int   `yaml:"rewrite_min_mb"`
		RewriteGrowth float64 `yaml:"rewrite_growth_ratio"`
	} `yaml:"aof"`
	Snapshot struct {
		Enabled bool          `yaml:"enabled"`
		Every   time.Duration `yaml:"every_seconds"`
	} `yaml:"snapshot"`
	Replication struct {
		Follow string `yaml:"follow"` // host:port
	} `yaml:"replication"`
	Limits struct {
		MaxClients int `yaml:"max_clients"`
		TCPBacklog int `yaml:"tcp_backlog"`
	} `yaml:"limits"`
	Safety struct {
		AllowFlushAll bool `yaml:"allow_flushall"`
	} `yaml:"safety"`
	Logging struct {
		Level string `yaml:"level"`
	} `yaml:"logging"`
}

func Load(path string) (*Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var c Config
	if err := yaml.Unmarshal(b, &c); err != nil {
		return nil, err
	}
	// convert seconds field to duration in seconds
	c.Snapshot.Every = c.Snapshot.Every * time.Second
	return &c, nil
}
