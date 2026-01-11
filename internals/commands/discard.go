package commands

import (
	"redis/internals/protocol"
	"redis/internals/state"
)

func Discard(v *protocol.Value, appState *state.AppState, userState *state.User) {
	if !userState.InTransaction {
		writeResponse(userState, &protocol.Value{Typ: protocol.ERROR, Err: "ERR DISCARD without MULTI"})
		return
	}

	userState.InTransaction = false
	userState.CommandQueue = nil
	writeResponse(userState, &protocol.Value{Typ: protocol.STRING, Str: "OK"})
}
