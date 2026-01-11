package commands

import (
	"redis/internals/protocol"
	"redis/internals/state"
)

func Discard(v *protocol.Value, appState *state.AppState, userState *state.User) *protocol.Value {
	if !userState.InTransaction {
		return &protocol.Value{Typ: protocol.ERROR, Err: "ERR DISCARD without MULTI"}
	}

	userState.InTransaction = false
	userState.CommandQueue = nil
	return &protocol.Value{Typ: protocol.STRING, Str: "OK"}
}
