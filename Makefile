.DEFAULT_GOAL := build

.PHONY: build test vet

build:
	mkdir -p bin
	version_output=$$(go run ./cmd/takk --version) && go build -o "bin/$${version_output%% *}" ./cmd/takk

test:
	go test ./...

vet:
	go vet ./...
