BINS=server proxy cli

.PHONY: all build run test fmt lint clean

all: build

build:
	mkdir -p bin
	go build -o bin/server ./cmd/server
	go build -o bin/proxy  ./cmd/proxy
	go build -o bin/cli    ./cmd/cli

run: build
	./bin/server -config ./configs/example.yaml

test:
	go test ./... -race -count=1

fmt:
	gofmt -s -w .

clean:
	rm -rf bin dist *.aof *.snap
