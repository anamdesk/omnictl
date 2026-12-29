.PHONY: build test fmt clean

build:
	go build -ldflags="-s -w" -o omnictl ./cmd/netctl/main.go

test:
	go test ./...

fmt:
	gofmt -w .

clean:
	rm -f omnictl
