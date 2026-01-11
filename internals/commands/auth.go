package commands

import (
	"redis/internals/protocol"
	"redis/internals/state"
)

// Auth handles authentication
// This is called directly from Handle() since it needs to modify userState
func Auth(v *protocol.Value, appState *state.AppState, userState *state.User) {
	if len(v.Array) < 2 {
		writeResponse(userState, &protocol.Value{Typ: protocol.ERROR, Err: "ERR wrong number of arguments for 'auth' command"})
		return
	}

	password := v.Array[1].Bulk
	if appState.GetPassword() == password {
		userState.Auth = true
		writeResponse(userState, &protocol.Value{Typ: protocol.STRING, Str: "OK"})
	} else {
		writeResponse(userState, &protocol.Value{Typ: protocol.ERROR, Err: "WRONGPASS invalid username-password pair"})
	}
}
