package main

import (
	"bufio"
	"fmt"
	"log"
	"net"

	"redis/internals/commands"
	"redis/internals/protocol"
	"redis/internals/state"
)

func main() {
	appState, err := state.InitAppState("config.yml")
	if err != nil {
		log.Fatal("Failed to initialize app state:", err)
	}

	l, err := net.Listen("tcp", ":6379")
	if err != nil {
		log.Fatal("Cannot listen on :6379")
	}

	defer l.Close()

	for {
		conn, err := l.Accept()
		if err != nil {
			fmt.Print(err)
		}

		log.Println("connection accepted on")
		go handleConnection(conn, appState)
	}
}

func handleConnection(conn net.Conn, appState *state.AppState) {
	r := bufio.NewReader(conn)
	userState := &state.User{Conn: conn, Auth: false}
	log.Println("connection accepted for", conn.LocalAddr().String())
	for {
		v := protocol.Value{}

		err := v.ReadArray(r)
		if err != nil {
			log.Println("Error reading array:", err)
			return
		}

		commands.Handle(userState, &v, appState)
	}
}
