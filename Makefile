.PHONY: build test fmt clean

VERSION ?= dev
LDFLAGS := -s -w -X main.version=$(VERSION)

build:
	go build -ldflags="$(LDFLAGS)" -o omnictl ./cmd/omnictl

test:
	go test ./...

fmt:
	gofmt -w .

clean:
	rm -f omnictl
