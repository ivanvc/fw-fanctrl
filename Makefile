BINARY = fw-fanctrl
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS = -s -w -X github.com/ivanvc/fw-fanctrl/internal/cli.Version=$(VERSION)

.PHONY: build install uninstall clean

build:
	CGO_ENABLED=0 go build -ldflags "$(LDFLAGS)" -o $(BINARY) .

install:
	./install.sh --local

uninstall:
	./install.sh --uninstall

clean:
	rm -f $(BINARY)
