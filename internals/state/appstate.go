package state

import (
	"redis/internals/ymlparser"
	"sync"
	"time"
)

type Val struct {
	Val string
	TTL time.Time
}

type DB struct {
	Hashtable map[string]*Val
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
			Hashtable: make(map[string]*Val),
		},
		config: cfg,
	}, nil
}

func (a *AppState) RequirePass() bool {
	return a.config.Auth.RequirePass != ""
}

func (a *AppState) GetPassword() string {
	return a.config.Auth.RequirePass
}
