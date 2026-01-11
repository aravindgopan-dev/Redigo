package commands

import (
	"redis/internals/protocol"
	"redis/internals/state"
)

func Exec(v *protocol.Value, appState *state.AppState, userState *state.User) *protocol.Value {
	if !userState.InTransaction {
		return &protocol.Value{Typ: protocol.ERROR, Err: "ERR EXEC without MULTI"}
	}

	results := make([]protocol.Value, 0, len(userState.CommandQueue))
	handlers := GetHandlers()

	for _, cmd := range userState.CommandQueue {
		if len(cmd.Array) == 0 {
			continue
		}

		operation := cmd.Array[0].Bulk
		handler, ok := handlers[operation]
		if !ok {
			results = append(results, protocol.Value{
				Typ: protocol.ERROR,
				Err: "ERR unknown command '" + operation + "'",
			})
			continue
		}

		result := handler(cmd, appState, userState)
		results = append(results, *result)
	}

	userState.InTransaction = false
	userState.CommandQueue = nil

	return &protocol.Value{
		Typ:   protocol.ARRAY,
		Array: results,
	}
}
