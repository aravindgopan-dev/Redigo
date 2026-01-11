package commands

import (
	"redis/internals/protocol"
	"redis/internals/state"
)

func Multi(v *protocol.Value, appState *state.AppState, userState *state.User) *protocol.Value {
	if userState.InTransaction {
		return &protocol.Value{Typ: protocol.ERROR, Err: "ERR MULTI calls can not be nested"}
	}

	userState.InTransaction = true
	userState.CommandQueue = make([]*protocol.Value, 0)
	return &protocol.Value{Typ: protocol.STRING, Str: "OK"}
}
