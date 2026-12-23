run:
	go run .

build:
	go build -o bin/server .

test:
	go test ./...

test-verbose:
	go test -v ./...

clean:
	rm -rf bin/
re: clean build

.PHONY: run build test clean re
