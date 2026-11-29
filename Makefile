BINARY := mihari
PREFIX ?= $(HOME)/.local

.PHONY: build test vet fmt install clean

build:
	go build -trimpath -ldflags "-s -w" -o $(BINARY) .

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -l -w .

install: build
	install -Dm755 $(BINARY) $(PREFIX)/bin/$(BINARY)

clean:
	rm -f $(BINARY)
