.PHONY: build build-shim build-worker build-plugin test clean

build: build-shim build-worker build-plugin

build-shim:
	mkdir -p bin rootfs
	gcc -O2 -Wall -Wextra -static -o bin/sandbox-shim shim/*.c

build-worker:
	mkdir -p bin
	go build -o bin/worker ./cmd/worker

build-plugin:
	mkdir -p bin
	gcc -O2 -Wall -Wextra -static -o bin/hello tests/plugins/hello/main.c

test: build
	go test ./...
	./bin/worker --plugin ./bin/hello

clean:
	rm -rf bin