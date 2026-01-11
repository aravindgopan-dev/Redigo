package state

import "sync"

type DB struct {
	Hashtable map[string]string
	Mutex     sync.RWMutex
}

type AppState struct {
	DB *DB
}

func InitAppState() *AppState {
	return &AppState{
		DB: &DB{
			Hashtable: make(map[string]string),
		},
	}
}
