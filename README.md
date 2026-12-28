# WebReg

```
Usage: webreg [options]

Options:
  -host string
    	Listen address (default "0.0.0.0")
  -port int
    	Listen port (default 8080)

API:
  GET /memory/{address}   Read one byte (200)
                          Text such as 0xFF by default, or one raw byte with
                          "Accept: application/octet-stream"
  PUT /memory/{address}   Write one byte (204)
                          Body is text such as 0xFF, or one raw byte with
                          "Content-Type: application/octet-stream"
  GET /memory             Read all 65536 bytes as raw binary (200)

  Addresses are 0 to 0xFFFF and values are 0 to 0xFF, written in decimal,
  0x (hex), 0b (binary) or 0o (octal). Invalid input returns 400.
  Memory starts zeroed and is lost when the server stops.

Examples:
  curl http://localhost:8080/memory/0x10
  curl -X PUT -d 0xFF http://localhost:8080/memory/0x10
  curl -o dump.bin http://localhost:8080/memory

Web UI:
  http://localhost:8080/
```

## build

```
$ make
```

## install

```
$ sudo make install
```

## License

MIT License
[LICENSE](./LICENSE)
