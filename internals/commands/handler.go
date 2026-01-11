package commands

import (
	"strings"

	"redis/internals/protocol"
	"redis/internals/state"
)

type HandlerType func(*protocol.Value, *state.AppState) *protocol.Value

func GetHandlers() map[string]HandlerType {
	return map[string]HandlerType{
		"GET":    Get,
		"SET":    Set,
		"DELETE": Delete,
		"EXISTS": Exists,
		"KEYS":   Keys,
		"EXPIRE": Expire,
		"TTL":    TTL,
	}
}

func isSafeCommand(operation string) bool {
	switch operation {
	case "AUTH", "HELLO", "PING", "QUIT":
		return true
	default:
		return false
	}
}

func Handle(userState *state.User, v *protocol.Value, appState *state.AppState) {
	if len(v.Array) == 0 {
		writeResponse(userState, &protocol.Value{Typ: protocol.ERROR, Err: "ERR empty command"})
		return
	}

	handlers := GetHandlers()

	operation := strings.ToUpper(v.Array[0].Bulk)

	if operation == "AUTH" {
		Auth(v, appState, userState)
		return
	}

	if appState.RequirePass() && !userState.Auth && !isSafeCommand(operation) {
		writeResponse(userState, &protocol.Value{Typ: protocol.ERROR, Err: "NOAUTH Authentication required"})
		return
	}

	if operation == "MULTI" {
		Multi(v, appState, userState)
		return
	}

	if operation == "EXEC" {
		Exec(v, appState, userState)
		return
	}

	if operation == "DISCARD" {
		Discard(v, appState, userState)
		return
	}

	if userState.InTransaction {
		userState.CommandQueue = append(userState.CommandQueue, v)
		writeResponse(userState, &protocol.Value{Typ: protocol.STRING, Str: "QUEUED"})
		return
	}

	handler, ok := handlers[operation]
	if !ok {
		writeResponse(userState, &protocol.Value{Typ: protocol.ERROR, Err: "ERR unknown command '" + operation + "'"})
		return
	}

	result := handler(v, appState)
	writeResponse(userState, result)
}
