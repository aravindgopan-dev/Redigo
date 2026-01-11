package commands

import (
	"redis/internals/protocol"
	"redis/internals/state"
	"time"
)

func TTL(v *protocol.Value, appState *state.AppState) *protocol.Value {
	if len(v.Array) != 2 {
		return &protocol.Value{
			Typ: protocol.ERROR,
			Err: "ERR wrong number of arguments for 'ttl' command",
		}
	}

	appState.DB.Mutex.RLock()
	defer appState.DB.Mutex.RUnlock()

	key := v.Array[1].Bulk
	val, exists := appState.DB.Hashtable[key]

	if !exists {
		return &protocol.Value{
			Typ: protocol.INTEGER,
			Num: -2,
		}
	}

	if isExpired(val) {
		return &protocol.Value{
			Typ: protocol.INTEGER,
			Num: -2,
		}
	}

	if val.TTL.IsZero() {
		return &protocol.Value{
			Typ: protocol.INTEGER,
			Num: -1,
		}
	}

	remaining := time.Until(val.TTL).Seconds()
	if remaining < 0 {
		remaining = 0
	}

	return &protocol.Value{
		Typ: protocol.INTEGER,
		Num: int(remaining),
	}
}
