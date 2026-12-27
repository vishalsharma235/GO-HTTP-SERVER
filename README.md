# GoScratch HTTP/1.1 Server (`GO-HTTP-SERVER`)

A modular HTTP/1.1 server built from scratch in Go (`package main`), designed for first-principles protocol handling, explicit request and response validation, centralized HTML error pages, Basic Authentication, cookie tracking, and repeatable `curl.exe` verification on Windows.

## What Was Built

- **Raw HTTP/1.1 Parsing & Validation** (`request.go`, `validate.go`)
  - Parses request lines, headers, and bodies from raw TCP streams.
  - Enforces HTTP version checks, URI length limits, `Content-Length` / payload bounds, and `Content-Type` allowlists.
- **CRUD & Static File Handlers** (`handlers.go`)
  - `GET`: Serves static files from `PublicDir` with `Content-Type`, `Content-Length`, and `Last-Modified` metadata.
  - `HEAD`: Returns response headers and computed `Content-Length` without a body.
  - `PUT`: Creates a new file (`201 Created`) or overwrites an existing file (`200 OK`).
  - `POST`: Creates a resource (`201 Created`) and avoids clobbering existing files using collision-safe naming.
  - `DELETE`: Protected by HTTP Basic Authentication (`401 Unauthorized` with `WWW-Authenticate` on missing or invalid credentials).
- **Centralized Response & Error Rendering** (`response.go`)
  - Builds `HTTP/1.1` responses with `Date`, `Server: GoScratch/0.1`, `Connection: close`, and computed `Content-Length`.
  - Issues an `id=<hex>; Max-Age=60; Path=/` cookie when no `Cookie` header is present.
  - Resolves error status pages via `buildErrorResponse`: `ErrorDir` first, then `PublicDir` fallback, then an inline `<h1>` fallback.
- **Connection & Concurrency Management** (`server.go`, `main.go`)
  - Uses a bounded semaphore to return `503 Service Unavailable` under overload and logs request outcomes.
- **Directory-Backed Configuration** (`config.go`)
  - Centralizes `PublicDir`, `ErrorDir`, `LogDir`, and Basic Auth credentials.

## Project Layout

```text
GO-HTTP-SERVER/
├── config.go
├── config_test.go
├── main.go
├── server.go
├── server_test.go
├── request.go
├── validate.go
├── response.go
├── response_test.go
├── handlers.go
├── errors/
│   ├── 401_Unauthorized.html
│   ├── 403_Forbidden.html
│   ├── 404_NotFound.html
│   ├── 405_NotAllowed.html
│   ├── 411_Length.html
│   ├── 413_Payload.html
│   ├── 414_URI_tooLong.html
│   ├── 415_Unsupported.html
│   ├── 503_ServiceUnavailable.html
│   └── 505_version.html
├── public/
└── logs/
```

## Build & Run (Windows PowerShell)

```powershell
go vet ./...
go test -count=1 -v ./...
go build -o httpserver.exe .
.\httpserver.exe
