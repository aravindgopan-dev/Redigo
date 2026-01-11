package commands

import (
	"redis/internals/protocol"
	"redis/internals/state"
)

func Exists(v *protocol.Value, appState *state.AppState, userState *state.User) *protocol.Value {
	if err := CheckAuth(appState, userState); err != nil {
		return err
	}
	if queued := CheckTransaction(userState, v); queued != nil {
		return queued
	}

	if len(v.Array) < 2 {
		return &protocol.Value{
			Typ: protocol.ERROR,
			Err: "ERR wrong number of arguments for 'exists' command",
		}
	}

	appState.DB.Mutex.Lock()
	defer appState.DB.Mutex.Unlock()

	existsCount := 0
	for i := 1; i < len(v.Array); i++ {
		key := v.Array[i].Bulk

		if deleteIfExpired(key, appState) {
			continue
		}

		if _, exists := appState.DB.Hashtable[key]; exists {
			existsCount++
		}
	}

	return &protocol.Value{
		Typ: protocol.INTEGER,
		Num: existsCount,
	}
}
