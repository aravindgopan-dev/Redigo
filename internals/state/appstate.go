package state

import (
	"redis/internals/aof"
	"redis/internals/eviction"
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
	DB       *DB
	AOF      *aof.AOF
	config   *ymlparser.Config
	Eviction *eviction.Manager
}

func InitAppState(configPath string) (*AppState, error) {
	cfg, err := ymlparser.LoadConfig(configPath)
	if err != nil {
		return nil, err
	}

	appState := &AppState{
		DB: &DB{
			Hashtable: make(map[string]*Val),
		},
		config:   cfg,
		Eviction: eviction.New(cfg.Memory.MaxMemoryPolicy),
	}

	if cfg.AOF.AppendOnly {
		aofPath := cfg.Data.Dir + "/" + cfg.AOF.AppendFile

		aofInstance, err := aof.New(aofPath)
		if err != nil {
			return nil, err
		}
		appState.AOF = aofInstance

		if err := aofInstance.Replay(appState); err != nil {
			return nil, err
		}
	}

	return appState, nil
}
func (a *AppState) Set(key, value string) {
	a.EvictIfNeeded()

	a.Eviction.Add(key)

	a.DB.Hashtable[key] = &Val{Val: value, TTL: time.Time{}}
}

func (a *AppState) EvictIfNeeded() {
	maxMem := a.config.Memory.MaxMemory
	policy := a.config.Memory.MaxMemoryPolicy

	if maxMem <= 0 {
		return
	}

	for len(a.DB.Hashtable) >= maxMem {
		a.evictOne(policy)
	}
}

func (a *AppState) evictOne(policy string) {
	var keyToEvict string

	if policy == "allkeys-random" {
		// Random eviction from map
		for k := range a.DB.Hashtable {
			keyToEvict = k
			break
		}
	} else {
		// Use eviction manager for LRU/FIFO
		keyToEvict = a.Eviction.PopEvict()
	}

	if keyToEvict != "" {
		a.Delete(keyToEvict)
	}
}

func (a *AppState) Delete(key string) {
	delete(a.DB.Hashtable, key)
	a.Eviction.Remove(key)
}

func (a *AppState) RecordAccess(key string) {
	a.Eviction.Access(key)
}

func (a *AppState) RequirePass() bool {
	return a.config.Auth.RequirePass != ""
}

func (a *AppState) GetPassword() string {
	return a.config.Auth.RequirePass
}

func (a *AppState) IsAOFEnabled() bool {
	return a.config.AOF.AppendOnly
}

func (a *AppState) GetAOFPath() string {
	return a.config.Data.Dir + "/" + a.config.AOF.AppendFile
}
