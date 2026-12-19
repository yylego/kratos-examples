# demo1kratos

A Kratos service with HTTP and gRPC transports, protobuf-first APIs, Wire injection, OpenAPI generation, and student CRUD using GORM and PostgreSQL. It follows the upstream [kratos-layout](https://github.com/go-kratos/kratos-layout) template.

## Features

- Kratos HTTP and gRPC service setup.
- Protobuf API definitions and generated Go code; `protoc-gen-go-errors` generates the error codes.
- The `validate` middleware checks required fields on single requests. Streamed changes use the same service checks as single writes.
- `StreamStudents` sends a page via gRPC and supports SSE at `/streams/students`. `SyncStudents` accepts changes and sends results via gRPC and WebSocket (`/sync/students`). See the [stream examples](../README.md#grpc-streams-sse-and-websocket).
- Config values overridable through environment variables with the `KRATOS_` prefix.
- OpenAPI generation.
- Wire injects dependencies.
- Layered `service`, `biz`, and `data` packages.

## Updates and queries

PUT `/students/{id}` accepts a FieldMask. Send `{"age":0,"update_mask":"age"}` to reset age and keep the name and class. Omit the mask to replace all editable fields.

Use `class_name` for an exact match and `sort` for sorting, e.g. `age desc,name`. See the [workspace guide](../README.md#updates-sorting-and-filters) for examples.

## Project Layout

```text
api/                  Protobuf APIs and generated bindings
cmd/demo1kratos/      Application entrypoint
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
go run ./cmd/demo1kratos -conf ./configs
```

Default ports are configured in `configs/config.yaml`:

- HTTP: `0.0.0.0:8001`
- gRPC: `0.0.0.0:9001`

The database source can be overridden without editing `configs/config.yaml`:

```bash
KRATOS_DATABASE_SOURCE='host=db port=5432 user=postgres password=*** dbname=kratos_examples_db sslmode=disable' go run ./cmd/demo1kratos -conf ./configs
```

In `data.database`, the sample enables `auto_migrate` to sync both tables at startup and disables `debug` to keep SQL traces off.

## Docker

```bash
docker build -t <your-image-name> .
docker run --rm -p 8001:8001 -p 9001:9001 \
  -v </path/to/your/configs>:/data/conf \
  <your-image-name>
```
