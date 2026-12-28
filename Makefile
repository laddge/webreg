.PHONY: build build-linux build-windows build-macos build-macos-arm all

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
