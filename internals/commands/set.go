package commands

import (
	"redis/internals/protocol"
	"redis/internals/state"
	"time"
)

// Set stores a key-value pair in the database
func Set(v *protocol.Value, appState *state.AppState) *protocol.Value {
	if len(v.Array) != 3 {
		return &protocol.Value{
			Typ: protocol.ERROR,
			Err: "ERR wrong number of arguments for 'set' command",
		}
	}

	appState.DB.Mutex.Lock()
	defer appState.DB.Mutex.Unlock()

	key := v.Array[1].Bulk
	value := v.Array[2].Bulk

	appState.DB.Hashtable[key] = &state.Val{
		Val: value,
		TTL: time.Time{},
	}

	return &protocol.Value{
		Typ: protocol.STRING,
		Str: "OK",
	}
}
