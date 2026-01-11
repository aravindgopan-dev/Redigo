package commands

import (
	"redis/internals/protocol"
	"redis/internals/state"
	"time"
)

func isExpired(val *state.Val) bool {
	if val.TTL.IsZero() {
		return false
	}
	return time.Now().After(val.TTL)
}

func deleteIfExpired(key string, appState *state.AppState) bool {
	val, exists := appState.DB.Hashtable[key]
	if !exists {
		return false
	}

	if isExpired(val) {
		delete(appState.DB.Hashtable, key)
		return true
	}

	return false
}

func writeResponse(userState *state.User, v *protocol.Value) {
	userState.Conn.Write(v.Marshal())
}
