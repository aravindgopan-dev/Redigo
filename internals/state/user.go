package state

import (
	"net"
	"redis/internals/protocol"
)

type User struct {
	Conn          net.Conn
	Auth          bool
	InTransaction bool
	CommandQueue  []*protocol.Value
}
