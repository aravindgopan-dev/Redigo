package commands

import (
	"redis/internals/protocol"
	"redis/internals/state"
)

func Exists(v *protocol.Value, appState *state.AppState) *protocol.Value {
	if len(v.Array) < 2 {
		return &protocol.Value{
			Typ: protocol.ERROR,
			Err: "ERR wrong number of arguments for 'exists' command",
		}
	}

	appState.DB.Mutex.RLock()
	defer appState.DB.Mutex.RUnlock()

	existsCount := 0
	for i := 1; i < len(v.Array); i++ {
		key := v.Array[i].Bulk
		if _, exists := appState.DB.Hashtable[key]; exists {
			existsCount++
		}
	}

	return &protocol.Value{
		Typ: protocol.INTEGER,
		Num: existsCount,
	}
}
