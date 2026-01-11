package commands

import (
	"fmt"
	"net"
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
	}
}

func Handle(conn net.Conn, v *protocol.Value, appState *state.AppState) {
	if len(v.Array) == 0 {
		conn.Write([]byte("-ERR empty command\r\n"))
		return
	}

	handlers := GetHandlers()

	operation := strings.ToUpper(v.Array[0].Bulk)
	handler, ok := handlers[operation]
	if !ok {
		conn.Write([]byte(fmt.Sprintf("-ERR unknown command '%s'\r\n", operation)))
		return
	}

	result := handler(v, appState)
	conn.Write(result.Marshal())
}
