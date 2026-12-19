# demo2kratos

A Kratos service with HTTP and gRPC transports, protobuf-first APIs, Wire injection, OpenAPI generation, and article CRUD using GORM and PostgreSQL. Articles belong to students in demo1kratos, which shares the same database. It follows the upstream [kratos-layout](https://github.com/go-kratos/kratos-layout) template.

## Features

- Kratos HTTP and gRPC service setup.
- Protobuf API definitions and generated Go code; `protoc-gen-go-errors` generates the error codes.
- The `validate` middleware checks required fields on single requests. Streamed changes use the same service checks as single writes.
- `StreamArticles` sends a page via gRPC and supports SSE at `/streams/articles`. `SyncArticles` accepts changes and sends results via gRPC and WebSocket (`/sync/articles`). See the [stream examples](../README.md#grpc-streams-sse-and-websocket).
- Config values overridable through environment variables with the `KRATOS_` prefix.
- OpenAPI generation.
- Wire injects dependencies.
- Layered `service`, `biz`, and `data` packages.

## Updates and queries

PUT `/articles/{id}` accepts a FieldMask. Send `{"content":"","update_mask":"content"}` to clear the content and keep the title and student ID. Omit the mask to replace all editable fields.

Use `title` for an exact match and `sort` for sorting, e.g. `title desc,id`. See the [workspace guide](../README.md#updates-sorting-and-filters) for examples.

## Project Layout

```text
api/                  Protobuf APIs and generated bindings
cmd/demo2kratos/      Application entrypoint
configs/              Local configuration
internal/server/      HTTP and gRPC server construction
internal/service/     Transport-facing service methods
internal/biz/         Usecases and GORM models
internal/data/        Database connection
proto3ps/             Protobuf dependencies (error code annotations)
openapi.yaml          Generated OpenAPI document
```

## Development Commands

Set up code generation tools:

```bash
make init
```

Regenerate API bindings and OpenAPI:

```bash
make api
```

Regenerate config protobufs:

```bash
make config
```

Run the complete generation sequence, Wire, and module cleanup:

```bash
make all
```

Build:

```bash
make build
```

Test:

```bash
go test ./...
```

## Run the Service

```bash
go run ./cmd/demo2kratos -conf ./configs
```

Default ports are configured in `configs/config.yaml`:

- HTTP: `0.0.0.0:8002`
- gRPC: `0.0.0.0:9002`

The database source can be overridden without editing `configs/config.yaml`:

```bash
KRATOS_DATABASE_SOURCE='host=db port=5432 user=postgres password=*** dbname=kratos_examples_db sslmode=disable' go run ./cmd/demo2kratos -conf ./configs
```

In `data.database`, the sample enables `auto_migrate` to sync both tables at startup and disables `debug` to keep SQL traces off.

## Docker

```bash
docker build -t <your-image-name> .
docker run --rm -p 8002:8002 -p 9002:9002 \
  -v </path/to/your/configs>:/data/conf \
  <your-image-name>
```
