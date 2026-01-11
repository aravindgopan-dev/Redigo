.PHONY: run build clean test stop

run:
	go run cmd/main.go

build:
	go build -o bin/redis-server cmd/main.go

clean:
	rm -rf bin/
	rm -f *.aof *.rdb

test:
	go test ./...

stop:
	lsof -ti:6379 | xargs kill -9 || true

restart: stop run
