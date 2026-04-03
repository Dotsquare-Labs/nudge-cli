.PHONY: build test lint clean

VERSION ?= dev
COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "none")
LDFLAGS  = -s -w -X main.version=$(VERSION) -X main.commit=$(COMMIT)

build:
	go build -ldflags "$(LDFLAGS)" -o nudge ./cmd/nudge

test:
	go test -race ./...

lint:
	go vet ./...

clean:
	rm -f nudge
