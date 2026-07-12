BINARY = fw-fanctrl

.PHONY: build install uninstall clean

build:
	CGO_ENABLED=0 go build -o $(BINARY) .

install:
	./install.sh --local

uninstall:
	./install.sh --uninstall

clean:
	rm -f $(BINARY)
