package commands

import (
	"redis/internals/protocol"
	"redis/internals/state"
)

// Get retrieves a value from the database
func Get(v *protocol.Value, appState *state.AppState) *protocol.Value {
	if len(v.Array) < 2 {
		return &protocol.Value{
			Typ: protocol.ERROR,
			Err: "ERR wrong number of arguments for 'get' command",
		}
	}

	appState.DB.Mutex.RLock()
	defer appState.DB.Mutex.RUnlock()

	key := v.Array[1].Bulk
	val, ok := appState.DB.Hashtable[key]

	if !ok {
		return &protocol.Value{Typ: protocol.NULL}
	}

	return &protocol.Value{
		Typ:  protocol.BULK,
		Bulk: val,
	}
}
