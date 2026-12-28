.PHONY: build build-linux build-windows build-macos build-macos-arm all install uninstall

PREFIX ?= /usr/local
BINDIR ?= $(PREFIX)/bin

ifeq ($(GOOS),windows)
  BINNAME := webreg.exe
else
  BINNAME := webreg
endif

build:
	go build -o bin/$(BINNAME) main.go

build-linux:
	GOOS=linux GOARCH=amd64 go build -o bin/linux/webreg main.go

build-windows:
	GOOS=windows GOARCH=amd64 go build -o bin/windows/webreg.exe main.go

build-macos:
	GOOS=darwin GOARCH=amd64 go build -o bin/macos/webreg main.go

build-macos-arm:
	GOOS=darwin GOARCH=arm64 go build -o bin/macos-arm/webreg main.go

all: build-linux build-windows build-macos build-macos-arm

# Does not depend on build, so that "sudo make install" works without go in root's PATH
install:
	@test -f bin/$(BINNAME) || { echo 'bin/$(BINNAME) not found. Run "make" first.' >&2; exit 1; }
	install -d $(DESTDIR)$(BINDIR)
	install -m 755 bin/$(BINNAME) $(DESTDIR)$(BINDIR)/$(BINNAME)

uninstall:
	rm -f $(DESTDIR)$(BINDIR)/$(BINNAME)
