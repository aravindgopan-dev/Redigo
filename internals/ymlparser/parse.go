package ymlparser

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {

	// data:
	Data struct {
		Dir string `yaml:"dir"`
	} `yaml:"data"`

	// aof:
	AOF struct {
		AppendOnly  bool   `yaml:"appendonly"`
		AppendFile  string `yaml:"appendfilename"`
		AppendFsync string `yaml:"appendfsync"`
	} `yaml:"aof"`

	// rdb:
	RDB struct {
		Save []struct {
			Seconds int `yaml:"seconds"`
			Changes int `yaml:"changes"`
		} `yaml:"save"`

		DBFilename string `yaml:"dbfilename"`
	} `yaml:"rdb"`

	// auth:
	Auth struct {
		RequirePass string `yaml:"requirepass"`
	} `yaml:"auth"`

	// memory:
	Memory struct {
		MaxMemory        int    `yaml:"maxmemory"`
		MaxMemoryPolicy  string `yaml:"maxmemory-policy"`
		MaxMemorySamples int    `yaml:"maxmemory-samples"`
	} `yaml:"memory"`
}

func LoadConfig(path string) (*Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config failed: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(b, &cfg); err != nil {
		return nil, fmt.Errorf("yaml parse failed: %w", err)
	} else {
		fmt.Printf("Config loaded \n")
		fmt.Println(cfg)
	}

	return &cfg, nil
}
