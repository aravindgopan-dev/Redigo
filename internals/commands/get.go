package commands

import (
	"redis/internals/protocol"
	"redis/internals/state"
)

// Get retrieves a value from the database
func Get(v *protocol.Value, appState *state.AppState, userState *state.User) *protocol.Value {
	if err := CheckAuth(appState, userState); err != nil {
		return err
	}
	if queued := CheckTransaction(userState, v); queued != nil {
		return queued
	}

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

	appState.RecordAccess(key)

	return &protocol.Value{
		Typ:  protocol.BULK,
		Bulk: valStruct.Val,
	}
}
