.DEFAULT_GOAL := build

.PHONY: build test vet e2e

build:
	mkdir -p bin
	version_output=$$(go run ./cmd/takk --version) && go build -o "bin/$${version_output%% *}" ./cmd/takk

test:
	go test ./...

vet:
	go vet ./...

e2e:
	go test -tags=e2e -count=1 -v ./e2e ./cmd/takk
