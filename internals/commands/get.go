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

	appState.DB.Mutex.Lock()
	defer appState.DB.Mutex.Unlock()

	key := v.Array[1].Bulk

	if deleteIfExpired(key, appState) {
		return &protocol.Value{Typ: protocol.NULL}
	}

	valStruct, ok := appState.DB.Hashtable[key]

	if !ok {
		return &protocol.Value{Typ: protocol.NULL}
	}

	return &protocol.Value{
		Typ:  protocol.BULK,
		Bulk: valStruct.Val,
	}
}
