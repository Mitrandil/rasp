# Makefile for rasp — terminal viewer for the OmGTU class schedule.
#
# Common usage:
#   make            # build the binary into ./rasp
#   sudo make install
#   sudo make uninstall
#   make all        # fmt + vet + test + build
#
# Override the install prefix:
#   make install PREFIX=$HOME/.local
#   make install DESTDIR=/tmp/stage PREFIX=/usr/local

BINARY  := rasp
PREFIX  ?= /usr/local
BINDIR  ?= $(PREFIX)/bin
DESTDIR ?=

GO      ?= go
GOFLAGS ?=

.DEFAULT_GOAL := build

.PHONY: all build install uninstall clean test fmt vet

all: fmt vet test build

build:
	$(GO) build $(GOFLAGS) -o $(BINARY) .

install: build
	install -d $(DESTDIR)$(BINDIR)
	install -m 755 $(BINARY) $(DESTDIR)$(BINDIR)/$(BINARY)

uninstall:
	rm -f $(DESTDIR)$(BINDIR)/$(BINARY)

clean:
	rm -f $(BINARY)

test:
	$(GO) test ./...

fmt:
	gofmt -w .

vet:
	$(GO) vet ./...
