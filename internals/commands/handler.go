package commands

import (
	"strings"

	"redis/internals/protocol"
	"redis/internals/state"
)

type HandlerType func(*protocol.Value, *state.AppState, *state.User) *protocol.Value

func GetHandlers() map[string]HandlerType {
	return map[string]HandlerType{
		"GET":     Get,
		"SET":     Set,
		"DELETE":  Delete,
		"EXISTS":  Exists,
		"KEYS":    Keys,
		"EXPIRE":  Expire,
		"TTL":     TTL,
		"AUTH":    Auth,
		"MULTI":   Multi,
		"EXEC":    Exec,
		"DISCARD": Discard,
	}
}

func Handle(userState *state.User, v *protocol.Value, appState *state.AppState) {
	if len(v.Array) == 0 {
		writeResponse(userState, &protocol.Value{Typ: protocol.ERROR, Err: "ERR empty command"})
		return
	}

	handlers := GetHandlers()
	operation := strings.ToUpper(v.Array[0].Bulk)

	handler, ok := handlers[operation]
	if !ok {
		writeResponse(userState, &protocol.Value{Typ: protocol.ERROR, Err: "ERR unknown command '" + operation + "'"})
		return
	}

	result := handler(v, appState, userState)
	writeResponse(userState, result)

	// Persist write commands to AOF if enabled
	if appState.AOF != nil && isWriteCommand(operation) {
		appState.AOF.Write(v)
	}

}

// isWriteCommand returns true for commands that modify data and should be persisted
func isWriteCommand(op string) bool {
	writeCommands := map[string]bool{
		"SET":    true,
		"DELETE": true,
		"EXPIRE": true,
	}
	return writeCommands[op]
}
