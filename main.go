package main

import (
  "embed"
  "flag"
  "fmt"
  "io"
  "io/fs"
  "log"
  "mime"
  "net"
  "net/http"
  "os"
  "path/filepath"
  "strconv"
  "strings"
  "sync"
  "time"
)

//go:embed static
var static embed.FS

type Memory struct {
  mu   sync.Mutex
  data [65536]byte
}

func (m *Memory) Read(addr uint16) byte {
  m.mu.Lock()
  defer m.mu.Unlock()

  return m.data[addr]
}

func (m *Memory) Write(addr uint16, value byte) {
  m.mu.Lock()
  defer m.mu.Unlock()

  m.data[addr] = value
}

func (m *Memory) ReadAll() []byte {
  m.mu.Lock()
  defer m.mu.Unlock()

  data := make([]byte, len(m.data))
  copy(data, m.data[:])

  return data
}

// Both parsers accept decimal, 0x (hex), 0b (binary) and 0o or 0 (octal).

func parseAddress(s string) (uint16, error) {
  addr, err := strconv.ParseUint(s, 0, 16)
  return uint16(addr), err
}

func parseValue(s string) (byte, error) {
  value, err := strconv.ParseUint(strings.TrimSpace(s), 0, 8)
  return byte(value), err
}

// wantsBinary reports whether the client prefers a raw byte over text.
// The first supported type in Accept wins (q-values are ignored); default is text.
func wantsBinary(r *http.Request) bool {
  for _, part := range strings.Split(strings.Join(r.Header.Values("Accept"), ","), ",") {
    mediaType, _, err := mime.ParseMediaType(part)
    if err != nil {
      continue
    }

    switch mediaType {
    case "application/octet-stream":
      return true
    case "text/plain", "text/*", "*/*":
      return false
    }
  }

  return false
}

// decodeValue reads a request body as one raw byte if it is sent as
// application/octet-stream, and as text otherwise.
func decodeValue(contentType string, body []byte) (byte, error) {
  mediaType, _, _ := mime.ParseMediaType(contentType)
  if mediaType != "application/octet-stream" {
    return parseValue(string(body))
  }

  if len(body) != 1 {
    return 0, fmt.Errorf("expected 1 byte, got %d", len(body))
  }

  return body[0], nil
}

// statusRecorder remembers the status code sent to the client.
type statusRecorder struct {
  http.ResponseWriter
  status int
}

func (r *statusRecorder) WriteHeader(status int) {
  r.status = status
  r.ResponseWriter.WriteHeader(status)
}

// logRequests logs every request, including those for the Web UI.
func logRequests(next http.Handler) http.Handler {
  return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
    start := time.Now()
    rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
    next.ServeHTTP(rec, r)
    log.Printf("%s %s %s %d %s", r.RemoteAddr, r.Method, r.URL.EscapedPath(), rec.status, time.Since(start))
  })
}

// allowCORS lets web pages from any origin use the API, and answers preflights.
func allowCORS(next http.Handler) http.Handler {
  return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
    h := w.Header()
    h.Set("Access-Control-Allow-Origin", "*")
    h.Set("Access-Control-Expose-Headers", "*")

    if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" {
      h.Set("Access-Control-Allow-Methods", "*")
      // The wildcard does not cover Authorization, so it is listed explicitly
      h.Set("Access-Control-Allow-Headers", "*, Authorization")
      h.Set("Access-Control-Max-Age", "86400")
      w.WriteHeader(http.StatusNoContent)
      return
    }

    next.ServeHTTP(w, r)
  })
}

const apiHelp = `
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
  CORS is open to all origins.

Examples:
  curl http://localhost:8080/memory/0x10
  curl -X PUT -d 0xFF http://localhost:8080/memory/0x10
  curl -o dump.bin http://localhost:8080/memory

Web UI:
  http://localhost:8080/
`

func usage() {
  out := flag.CommandLine.Output()
  fmt.Fprintf(out, "Usage: %s [options]\n\nOptions:\n", filepath.Base(os.Args[0]))
  flag.PrintDefaults()
  fmt.Fprint(out, apiHelp)
}

// webUIURL returns a URL that a browser on this machine can open.
// Wildcard listen addresses such as 0.0.0.0 are replaced with localhost.
func webUIURL(host string, port int) string {
  if ip := net.ParseIP(host); host == "" || (ip != nil && ip.IsUnspecified()) {
    host = "localhost"
  }

  return "http://" + net.JoinHostPort(host, strconv.Itoa(port)) + "/"
}

func main() {
  host := flag.String("host", "0.0.0.0", "Listen address")
  port := flag.Int("port", 8080, "Listen port")

  flag.Usage = usage
  flag.Parse()

  if *port < 1 || *port > 65535 {
    log.Fatal("Port must be between 1 and 65535")
  }

  memory := &Memory{}

  mux := http.NewServeMux()

  // Read one byte
  mux.HandleFunc("GET /memory/{address}", func(w http.ResponseWriter, r *http.Request) {
    addr, err := parseAddress(r.PathValue("address"))
    if err != nil {
      http.Error(w, "Invalid address", http.StatusBadRequest)
      return
    }

    value := memory.Read(addr)
    w.Header().Set("Vary", "Accept")

    if wantsBinary(r) {
      w.Header().Set("Content-Type", "application/octet-stream")
      w.Write([]byte{value})
      return
    }

    w.Header().Set("Content-Type", "text/plain; charset=utf-8")
    fmt.Fprintf(w, "0x%02X\n", value)
  })

  // Write one byte
  mux.HandleFunc("PUT /memory/{address}", func(w http.ResponseWriter, r *http.Request) {
    addr, err := parseAddress(r.PathValue("address"))
    if err != nil {
      http.Error(w, "Invalid address", http.StatusBadRequest)
      return
    }

    body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 64))
    if err != nil {
      http.Error(w, "Invalid value", http.StatusBadRequest)
      return
    }

    value, err := decodeValue(r.Header.Get("Content-Type"), body)
    if err != nil {
      http.Error(w, "Invalid value", http.StatusBadRequest)
      return
    }

    memory.Write(addr, value)

    w.WriteHeader(http.StatusNoContent)
  })

  // Read entire memory
  mux.HandleFunc("GET /memory", func(w http.ResponseWriter, r *http.Request) {
    data := memory.ReadAll()

    w.Header().Set("Content-Type", "application/octet-stream")
    w.Header().Set("Content-Length", strconv.Itoa(len(data)))

    w.Write(data)
  })

  // Web UI
  web, err := fs.Sub(static, "static")
  if err != nil {
    log.Fatal(err)
  }

  mux.Handle("/", http.FileServer(http.FS(web)))

  addr := net.JoinHostPort(*host, strconv.Itoa(*port))

  server := &http.Server{
    Addr:              addr,
    Handler:           logRequests(allowCORS(mux)),
    ReadHeaderTimeout: 5 * time.Second,
  }

  fmt.Printf("Byte Storage listening on http://%s\n", addr)
  fmt.Printf("Web UI: %s\n", webUIURL(*host, *port))

  log.Fatal(server.ListenAndServe())
}
