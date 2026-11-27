# event-manager

The start of an event management REST API in Go, on [Echo v5](https://echo.labstack.com) with
[zap](https://github.com/uber-go/zap) logging.

So far it starts an Echo server with request logging on the port from `PORT` (read from `.env` with godotenv). There
are no routes yet. The zap logger in `utils/logger.go` (coloured console output, `02 Jan 03:04:05 PM` timestamps) is
the one [gos](https://github.com/AbiXnash/gos) puts into new projects.

## Run it

```bash
echo "PORT=8080" > .env
go run ./internals/cmd
```

Or with live reload: `air` (builds `./tmp/event-manager` from `./internals/cmd`, see `.air.toml`).

## Layout

| Path | What it is |
|------|------------|
| `internals/cmd/main.go` | Entry point |
| `internals/server/server.go` | Reads `PORT` and starts Echo with the request logger |
| `utils/logger.go` | Shared zap logger (`logger.GetInstance()`) |
| `cmd` | A compiled macOS binary that got committed. It isn't source; rebuild it with `go build -o cmd ./internals/cmd` |
