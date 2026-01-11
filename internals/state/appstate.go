package state

import (
	"redis/internals/ymlparser"
	"sync"
)

type DB struct {
	Hashtable map[string]string
	Mutex     sync.RWMutex
}

type AppState struct {
	DB     *DB
	config *ymlparser.Config
}

func InitAppState(configPath string) (*AppState, error) {
	cfg, err := ymlparser.LoadConfig(configPath)
	if err != nil {
		return nil, err
	}

	return &AppState{
		DB: &DB{
			Hashtable: make(map[string]string),
		},
		config: cfg,
	}, nil
}
