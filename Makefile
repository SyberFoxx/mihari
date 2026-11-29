BINARY  := mihari
PREFIX  ?= $(HOME)/.local
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
DATE    ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)

LDFLAGS := -s -w -X main.version=$(VERSION) -X main.commit=$(COMMIT) -X main.date=$(DATE)

DIST    := dist
TARGETS := linux/amd64 linux/arm64 darwin/amd64 darwin/arm64

.PHONY: build test vet race fmt install dist shot clean

build:
	go build -trimpath -ldflags "$(LDFLAGS)" -o $(BINARY) .

test:
	go test ./...

race:
	go test -race ./...

vet:
	go vet ./...

fmt:
	gofmt -l -w .

install: build
	install -Dm755 $(BINARY) $(PREFIX)/bin/$(BINARY)

# dist cross-compiles every target, packs a tarball with its docs and writes
# the checksums the release page publishes.
dist:
	rm -rf $(DIST)
	mkdir -p $(DIST)
	@for target in $(TARGETS); do \
		os=$${target%%/*}; arch=$${target##*/}; \
		name=$(BINARY)_$(VERSION)_$${os}_$${arch}; \
		echo "building $$name"; \
		GOOS=$$os GOARCH=$$arch CGO_ENABLED=0 \
			go build -trimpath -ldflags "$(LDFLAGS)" -o $(DIST)/$$name/$(BINARY) . || exit 1; \
		cp README.md LICENSE $(DIST)/$$name/; \
		tar -C $(DIST) -czf $(DIST)/$$name.tar.gz $$name; \
		rm -rf $(DIST)/$$name; \
	done
	cd $(DIST) && sha256sum *.tar.gz > checksums.txt && cat checksums.txt

# shot regenerates the README screenshot from a real frame.
shot: build
	COLORTERM=truecolor ./$(BINARY) --snapshot --size 118x34 > /tmp/mihari-frame.ansi
	python3 scripts/ansi2svg.py /tmp/mihari-frame.ansi docs/screenshot.svg

clean:
	rm -f $(BINARY)
	rm -rf $(DIST)
