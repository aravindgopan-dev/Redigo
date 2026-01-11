package state

import (
	"log"
	"redis/internals/protocol"
	"redis/internals/ymlparser"
	"strings"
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
	AOF    *AOF
	config *ymlparser.Config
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
		config: cfg,
	}

	// Initialize AOF if enabled
	if cfg.AOF.AppendOnly {
		aofPath := cfg.Data.Dir + "/" + cfg.AOF.AppendFile

		// Open AOF for writing new commands
		aofInstance, err := NewAOF(aofPath)
		if err != nil {
			return nil, err
		}
		appState.AOF = aofInstance

		// Replay existing AOF file to restore state
		commands, err := aofInstance.Replay()
		if err != nil {
			return nil, err
		}
		for _, v := range commands {
			appState.replayCommand(&v)
		}
	}

	return appState, nil
}

// replayCommand applies a command from AOF to restore state (no auth required)
func (a *AppState) replayCommand(v *protocol.Value) {
	if len(v.Array) == 0 {
		return
	}

	operation := strings.ToUpper(v.Array[0].Bulk)

	switch operation {
	case "SET":
		if len(v.Array) >= 3 {
			key := v.Array[1].Bulk
			value := v.Array[2].Bulk
			a.DB.Hashtable[key] = &Val{Val: value, TTL: time.Time{}}
			log.Printf("AOF replay: SET %s", key)
		}
	case "DELETE":
		if len(v.Array) >= 2 {
			key := v.Array[1].Bulk
			delete(a.DB.Hashtable, key)
			log.Printf("AOF replay: DELETE %s", key)
		}
	
	}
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
