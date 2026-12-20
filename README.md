# go-http-server

A tiny Go HTTP server with no dependencies beyond the standard library.

## Endpoints

| Path | What it does |
| --- | --- |
| `/` | HTML landing page with a request counter |
| `/healthz` | Health check, returns `ok` |
| `/time` | Current server time as JSON |
| `/quote` | Random programming quote as JSON |
| `/echo?name=Go` | Greets the given name back |

## Run locally

```sh
go run .
```

Then open http://localhost:8080.

Set `PORT` to listen elsewhere:

```sh
PORT=9090 go run .
```

## Build

```sh
go build -o go-http-server .
```
