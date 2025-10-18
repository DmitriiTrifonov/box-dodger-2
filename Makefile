.PHONY: run

bin/:
	mkdir bin

run:
	go run cmd/box-dodger-2/main.go

build: bin/
	go build -o bin/box-dodger-2 cmd/box-dodger-2/main.go

run-built: bin/box-dodger-2
	./bin/box-dodger-2

bin/box-dodger-2: build
