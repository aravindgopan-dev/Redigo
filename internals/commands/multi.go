package commands

import (
	"redis/internals/protocol"
	"redis/internals/state"
)

func Multi(v *protocol.Value, appState *state.AppState, userState *state.User) {
	if userState.InTransaction {
		writeResponse(userState, &protocol.Value{Typ: protocol.ERROR, Err: "ERR MULTI calls can not be nested"})
		return
	}

	userState.InTransaction = true
	userState.CommandQueue = make([]*protocol.Value, 0)
	writeResponse(userState, &protocol.Value{Typ: protocol.STRING, Str: "OK"})
}
