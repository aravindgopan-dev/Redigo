package commands

import (
	"redis/internals/protocol"
	"redis/internals/state"
)

func Exec(v *protocol.Value, appState *state.AppState, userState *state.User) {
	if !userState.InTransaction {
		writeResponse(userState, &protocol.Value{Typ: protocol.ERROR, Err: "ERR EXEC without MULTI"})
		return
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

		result := handler(cmd, appState)
		results = append(results, *result)
	}

	userState.InTransaction = false
	userState.CommandQueue = nil

	response := &protocol.Value{
		Typ:   protocol.ARRAY,
		Array: results,
	}
	writeResponse(userState, response)
}
