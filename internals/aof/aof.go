package aof

import (
	"bufio"
	"io"
	"os"
	"path/filepath"
	"sync"

	"log"
	"redis/internals/protocol"
	"strings"
)

type StateReceiver interface {
	Set(key, value string)
	Delete(key string)
}

type AOF struct {
	file   *os.File
	path   string
	mu     sync.RWMutex
	closed bool
}

func New(path string) (*AOF, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return nil, err
	}

	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, err
	}

	return &AOF{
		file: f,
		path: path,
	}, nil
}

func (a *AOF) Write(cmd *protocol.Value) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.closed {
		return os.ErrClosed
	}

	_, err := a.file.Write(cmd.Marshal())
	return err
}

func (a *AOF) Sync() error {
	a.mu.RLock()
	defer a.mu.RUnlock()

	if a.closed {
		return os.ErrClosed
	}

	return a.file.Sync()
}

func (a *AOF) Close() error {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.closed {
		return nil
	}

	a.closed = true

	return a.file.Close()
}

func (a *AOF) Replay(state StateReceiver) error {
	a.mu.RLock()
	defer a.mu.RUnlock()

	f, err := os.OpenFile(a.path, os.O_RDONLY, 0644)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	defer f.Close()

	commands, err := parse(f)
	if err != nil {
		return err
	}

	for _, v := range commands {
		if len(v.Array) == 0 {
			continue
		}

		operation := strings.ToUpper(v.Array[0].Bulk)

		switch operation {
		case "SET":
			if len(v.Array) >= 3 {
				key := v.Array[1].Bulk
				value := v.Array[2].Bulk
				state.Set(key, value)
				log.Printf("AOF replay: SET %s", key)
			}
		case "DELETE":
			if len(v.Array) >= 2 {
				key := v.Array[1].Bulk
				state.Delete(key)
				log.Printf("AOF replay: DELETE %s", key)
			}
		}
	}

	return nil
}

func parse(r io.Reader) ([]protocol.Value, error) {
	reader := bufio.NewReader(r)
	// Optimization 3: Preallocate slice to reduce allocations
	commands := make([]protocol.Value, 0)

	for {
		var v protocol.Value
		if err := v.ReadArray(reader); err != nil {
			if err == io.EOF {
				break
			}
			if err.Error() == "empty line" {
				continue
			}
			return commands, err
		}
		commands = append(commands, v)
	}

	return commands, nil
}
