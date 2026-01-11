package aof

import (
	"bufio"
	"io"
	"os"
	"path/filepath"
	"sync"

	"redis/internals/protocol"
)

// bufferPool reduces GC pressure by reusing byte slices for writes
var bufferPool = sync.Pool{
	New: func() interface{} {
		return make([]byte, 0, 4096)
	},
}

type AOF struct {
	file   *os.File
	writer *bufio.Writer // Optimization 1: Buffered writer for reduced syscalls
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
		file:   f,
		writer: bufio.NewWriter(f), // Optimization 1: Wrap file with buffered writer
		path:   path,
	}, nil
}

func (a *AOF) Write(cmd *protocol.Value) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.closed {
		return os.ErrClosed
	}

	// Optimization 6: Use pooled buffer to reduce allocations
	buf := bufferPool.Get().([]byte)
	buf = buf[:0] // Reset length, keep capacity
	defer bufferPool.Put(buf)

	data := cmd.Marshal()
	buf = append(buf, data...)

	_, err := a.writer.Write(buf)
	return err
}

// Optimization 2: Use RLock since Sync doesn't modify struct fields
func (a *AOF) Sync() error {
	a.mu.RLock()
	defer a.mu.RUnlock()

	if a.closed {
		return os.ErrClosed
	}

	// Flush the buffered writer first
	if err := a.writer.Flush(); err != nil {
		return err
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

	// Flush buffered writer before closing
	if err := a.writer.Flush(); err != nil {
		return err
	}

	return a.file.Close()
}

// Optimization 5: Add lock protection during replay to prevent data races
func (a *AOF) Replay() ([]protocol.Value, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()

	f, err := os.OpenFile(a.path, os.O_RDONLY, 0644)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	defer f.Close()

	return parse(f)
}

func parse(r io.Reader) ([]protocol.Value, error) {
	reader := bufio.NewReader(r)
	// Optimization 3: Preallocate slice to reduce allocations
	commands := make([]protocol.Value, 0, 256)

	for {
		var v protocol.Value
		if err := v.ReadArray(reader); err != nil {
			if err == io.EOF {
				break
			}
			// Optimization 4: Return error instead of silently ignoring
			return commands, err
		}
		commands = append(commands, v)
	}

	return commands, nil
}
