package commands

import (
	"redis/internals/protocol"
	"redis/internals/state"
)

// Auth handles authentication
func Auth(v *protocol.Value, appState *state.AppState, userState *state.User) *protocol.Value {
	if len(v.Array) < 2 {
		return &protocol.Value{Typ: protocol.ERROR, Err: "ERR wrong number of arguments for 'auth' command"}
	}

	password := v.Array[1].Bulk
	if appState.GetPassword() == password {
		userState.Auth = true
		return &protocol.Value{Typ: protocol.STRING, Str: "OK"}
	}
	return &protocol.Value{Typ: protocol.ERROR, Err: "WRONGPASS invalid username-password pair"}
}
