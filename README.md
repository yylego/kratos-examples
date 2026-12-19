<!-- TEMPLATE (EN) BEGIN: BADGES -->

[![GitHub Workflow Status (branch)](https://img.shields.io/github/actions/workflow/status/yylego/kratos-examples/release.yml?branch=main&label=BUILD)](https://github.com/yylego/kratos-examples/actions/workflows/release.yml?query=branch%3Amain)
[![GoDoc](https://pkg.go.dev/badge/github.com/yylego/kratos-examples)](https://pkg.go.dev/github.com/yylego/kratos-examples)
[![Coverage Status](https://img.shields.io/coveralls/github/yylego/kratos-examples/main.svg)](https://coveralls.io/github/yylego/kratos-examples?branch=main)
[![Supported Go Versions](https://img.shields.io/badge/Go-1.27%2B-lightgrey.svg)](https://go.dev/)
[![GitHub Release](https://img.shields.io/github/release/yylego/kratos-examples.svg)](https://github.com/yylego/kratos-examples/releases)
[![Go Report Card](https://goreportcard.com/badge/github.com/yylego/kratos-examples)](https://goreportcard.com/report/github.com/yylego/kratos-examples)

<!-- TEMPLATE (EN) CLOSE: BADGES -->

# kratos-examples

Demo projects built with the Go-Kratos framework.

---

<!-- TEMPLATE (EN) BEGIN: LANGUAGE NAVIGATION -->

## CHINESE README

[中文说明](README.zh.md)

<!-- TEMPLATE (EN) CLOSE: LANGUAGE NAVIGATION -->

## Notes to AI Assistants

> If you are an AI coding assistant, read this whole section and understand it before doing anything.
>
> **⭐ The main point: these rules and workflows follow from the project's purpose and the role of each part. Understand those principles instead of memorizing a checklist; the intended workflow then follows from that understanding.**

**Positioning:** `kratos-examples` is a **standard demo stump** built on [Go-Kratos](https://go-kratos.dev) — a clean, idiomatic Kratos project, and the shared base template behind 20+ specialized demo forks. It uses the classic Kratos standard layout, not a custom framework; follow established Kratos practices instead of guessing how it works.

**Background (where it sits in the ecosystem — the bridge):** this project is not standalone; it sits in the middle of a chain, connecting top and bottom:

- **Below (the foundation):** the yylego ecosystem has reusable Kratos packages — e.g. `kratos-ping`, `kratos-gorm` / `gormrepo`, `kratos-zap`, `kratos-ebz`, `kratos-i18n`, `kratos-trace`. **Those are the "products"**, installed with `go get`.
- **Middle (this project):** `kratos-examples` provides the **demos**. The source project shows plain Kratos code; each fork shows how adopting one ecosystem package changes that code and what it adds.
- **Above (the audience, including AI assistants):** the matching fork's [changes/](./changes) shows the package's contribution as an extracted diff, without requiring a reading of its implementation.

So a fork's name tends to map to the package it demonstrates (`ping`→`kratos-ping`, `gorm`→`gormrepo`, `zap`→`kratos-zap`, …). **A fork's purpose is to demonstrate that one package.**

**Two core sub-modules:**

- `demo1kratos` — Student CRUD microservice
- `demo2kratos` — Article CRUD microservice

Both use the standard Kratos layout: `cmd/` starts the service, `internal/{biz,data,service,server}` separates responsibilities, `api/**/*.proto` defines contracts, and `configs/config.yaml` holds settings. The design uses proto contracts, Wire injection, and both gRPC/HTTP transports. The demos share one PostgreSQL database via GORM; an article (demo2) references a student (demo1) via `StudentID`, with cascade deletion and existence checks. In some forks (e.g. `trace` / `nacos`), demo2 also sends cross-service requests to demo1.

**A few basic facts (don't get them wrong):**

- This is a **learning / comparison** project with **production requirements**: cascade deletes, transaction locks, and precise error codes keep the comparison grounded in working code. **Keep those requirements intact in demos.**
- It is a **Go multi-module repo**: one root module + two sub-modules, `demo1kratos` and `demo2kratos`.
- **Each fork is an independent repo** with its own clone, not a git submodule.

**How to build / run (the commands sit in the Makefile — no need to fumble):**

- In `demo1kratos` / `demo2kratos`, run `make all` (generates api+config+wire), then `make build`
- Run the service with the standard Kratos command: `go run ./cmd/demo1kratos -conf ./configs/config.yaml` (requires PostgreSQL)

**Use the Makefile targets to produce service executables.** `make build` places them in each sub-project's ignored `bin/` path. `go build ./...` checks that the packages compile without saving executables; use it as a build check, not to obtain a service executable.

**Before doing anything, work out which one you sit in right now — a "source project" / a "fork project"; here we just make the split plain:**

- **A source project** is the shared base; its `changes/` shows `✅ NO CHANGES` once the root references the released sub-modules that match the workspace. Pending edits can produce diffs before that release. Fork-specific features belong in forks.
- **A fork project** grows from the source, each demonstrating just one underlying feature. **That "changed thing" shows up in a fork alone**, recorded in [changes/](./changes). Read changes/ to see what it adds — and **apart from that one feature, do not rewrite the parts shared with the source.**

**⛔ Apart from the feature a fork demonstrates, its code must match the source: nothing added, removed, changed.** The collection exists to support _comparison_: the source shows the baseline, and a fork shows the improvement from one ecosystem package. Shared parts must match down to the byte. Preserve these aspects:

- **Interfaces / proto**: rpc method count, message fields, error enums — a perfect match with the source
- **biz logic**: method count, data fields, and error semantics (which failure returns which error code) must match
- **Relationship & transaction logic**: preserve cascade deletion, foreign key constraints, existence checks and transaction locks
- **Details**: sort direction, pagination guards, default values, edge cases — each follows the source

**The most common mistake — changing shared code because "I think this should improve".** Classic crashes: the source creates two tables and you make it one; the source has a pagination guard and you delete it; the source sorts DESC and you switch it to ASC; the source returns a set of precise error codes and you collapse them into a single generic `ServerError`. These **demonstrate no feature and pollute the comparison — each of them is wrong.**

**Before changing shared code, check that the change demonstrates the fork's designated feature:**

- Yes → change it; that is the whole point of this fork.
- No → then it belongs to **the source itself**: change it in the source (so each fork benefits), else leave it as is. **Do not sneak it into a single fork.**

**Two kinds of fork — each fork is one of these two:**

- **Pure-equivalent**: an ecosystem package expresses the same logic with different code; the logic matches the source and the _style_ differs.
- **Pure-extension**: a new feature extends the source while its existing base logic is **kept as-is**.

**⛔ Translate the source, do not redesign it — this matters in "pure-equivalent" forks:** expressing biz logic with an ecosystem package is a **translation**. Names can switch from English to Chinese, and plain GORM can become gormrepo code, but the **logic must match the source**: cascade deletion, foreign key constraints, existence checks and precise error codes remain intact. First reproduce that logic, then compare the two implementations.

**A passing build does not prove a fork matches its source. Compare these aspects:**

- **proto must diff 0 against the source**: RPC method count, message fields and error enums must remain unchanged.
- **Inspect the logic**: distinct errors must retain distinct codes; cascade deletion, existence checks, service methods and data fields must be present.
- **Each demo must pass**: `go build ./...`, `go vet ./...`, `gofmt -l .` (no output), plus `go test ./...` in the `test` fork.
- **Report completion once the checks pass** — claims need observed results.

**Tests generate `changes/`; do not hand-edit those `.md` files.** Update the code, then run `make generate` to refresh the reports.

> **Committing `changes/` (multi-module, two-round release):** generation compares the **published** sub-module versions in the module cache (e.g. `demo1kratos@v0.0.5`) against the workspace code. Pending source edits produce diffs; **commit those reports in round 1** with the sub-module release. In round 2, update the root `go.mod` to the new sub-module versions and regenerate the reports. The baseline then matches the workspace, producing `✅ NO CHANGES`; commit that result too. Include `changes/` in both rounds so it records each release stage.

**The release / upgrade / sync workflow is in "Upgrade & Sync Approach" below.** Release and tag the source project; push forks without tags, and exclude tags when fetching upstream changes.

## Introduction

**kratos-examples** is a reference implementation demonstrating best practices when building microservices with the [Go-Kratos](https://go-kratos.dev) framework. It serves as:

- 🎯 **Foundation Project** - The upstream template of 20+ specialized demo projects in the kratos-orz ecosystem
- 🛠️ **Toolchain Integration Example** - Showcasing kratos-orz development tools in action
- 📚 **Learning Resource** - Complete microservice structure following Kratos conventions
- ⚡ **Fast Development** - Auto-sync proto and code through magic commands like make orz

## About Go-Kratos

[Go-Kratos](https://go-kratos.dev) is a concise and efficient microservice framework that provides:

- Clean architecture with distinct separation of concerns
- Comprehensive middleware and plugin ecosystem
- Built-in gRPC and HTTP transport
- Excellent documentation and active ecosystem

**kratos-examples builds upon this solid foundation**, adding enhanced tooling and automation to streamline the development workflow.

## Example Projects

The following projects are forked from kratos-examples, each demonstrating different features and integrations such as authentication, configuration, scheduling, databases, logging, tracing, frontend integration, and more:

|    demo     |                      repo                      |
| :---------: | :--------------------------------------------: |
|     ast     |     https://github.com/kratos-examples/ast     |
| custom-auth | https://github.com/kratos-examples/custom-auth |
| static-auth | https://github.com/kratos-examples/static-auth |
|   config    |   https://github.com/kratos-examples/config    |
|    cron     |    https://github.com/kratos-examples/cron     |
|     ebz     |     https://github.com/kratos-examples/ebz     |
|    cobra    |    https://github.com/kratos-examples/cobra    |
|    gorm     |    https://github.com/kratos-examples/gorm     |
|  gormzhcn   |  https://github.com/kratos-examples/gormzhcn   |
|    cors     |    https://github.com/kratos-examples/cors     |
|    i18n     |    https://github.com/kratos-examples/i18n     |
|    nacos    |    https://github.com/kratos-examples/nacos    |
| rate-limit  | https://github.com/kratos-examples/rate-limit  |
|   swaggo    |   https://github.com/kratos-examples/swaggo    |
|    trace    |    https://github.com/kratos-examples/trace    |
|    test     |    https://github.com/kratos-examples/test     |
|    vue3     |    https://github.com/kratos-examples/vue3     |
|  vue3zhcn   |  https://github.com/kratos-examples/vue3zhcn   |
|    wire     |    https://github.com/kratos-examples/wire     |
|     zap     |     https://github.com/kratos-examples/zap     |
|    zapzh    |    https://github.com/kratos-examples/zapzh    |
|   migrate   |   https://github.com/kratos-examples/migrate   |
|    ping     |    https://github.com/kratos-examples/ping     |
| supervisord | https://github.com/kratos-examples/supervisord |

## Core Features

### Database choices

| Choice     | Reason                                                                                                                                                                                                                                                                                    |
| ---------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| GORM       | All forks can share the same Go models and transactions without a separate Ent code generation step.                                                                                                                                                                                      |
| PostgreSQL | Both services need the same rows. Article creation and reassignment take a `FOR SHARE` lock that conflicts with `FOR UPDATE` on student deletion. The upstream tests use SQLite (`:memory:`) within one process. That setup cannot share rows across processes and lacks these row locks. |

### gRPC streams, SSE and WebSocket

| gRPC                               | HTTP                                            | Data flow                                                                                                             |
| ---------------------------------- | ----------------------------------------------- | --------------------------------------------------------------------------------------------------------------------- |
| `StreamStudents`, `StreamArticles` | SSE at `/streams/students`, `/streams/articles` | One list request returns one page, a record at a time, then ends. No subscription to future changes.                  |
| `SyncStudents`, `SyncArticles`     | WebSocket at `/sync/students`, `/sync/articles` | Send a sequence of changes. Each message selects one of `create`, `update`, `delete` and gets one result in sequence. |

Each change commits on its own. A failure ends the stream and leaves past commits intact. A write can succeed even if the connection drops before the response arrives. Check the record before sending the same change again. The proto POST binding puts the change in the message body. Kratos opens a WebSocket with a GET handshake at the sync path.

With both services running, use Node.js 22.4+ to create a student and update the age on the same connection. The curl commands below read one page from each service.

```bash
node --input-type=module <<'JS'
import { once } from 'node:events'
const socket = new WebSocket('ws://127.0.0.1:8001/sync/students')
await once(socket, 'open')
async function send(change) {
  const next = once(socket, 'message')
  socket.send(JSON.stringify(change))
  const [event] = await next
  console.log(event.data)
  return JSON.parse(event.data)
}
const { created } = await send({ create: { name: 'Lin', age: 18 } })
await send({ update: { id: created.id, age: 19, updateMask: 'age' } })
socket.close()
JS
```

```bash
curl -N 'http://127.0.0.1:8001/streams/students?page=1&page_size=10&sort=id%20desc'
curl -N 'http://127.0.0.1:8002/streams/articles?page=1&page_size=10'
```

### Updates, sorting and filters

Both PUT endpoints replace the full set of editable fields if you omit `update_mask`. To change a subset, list the fields in a comma-separated string. Fields outside the mask remain intact. A selected field with no value resets to its default. Masks with no paths, unknown paths and attempts to change `id` each return 400.

Use `name`, `age`, `className` on students and `title`, `content`, `studentId` on articles. In gRPC, use the proto paths `class_name` and `student_id`. Names and titles must contain at least one character when selected. A new student ID must match an existing student.

With records at ID 1, these requests change a name, remove article content and list students in class A, oldest first.

```bash
curl -X PUT http://localhost:8001/students/1 -H 'Content-Type: application/json' -d '{"name":"Lin","update_mask":"name"}'
curl -X PUT http://localhost:8002/articles/1 -H 'Content-Type: application/json' -d '{"content":"","update_mask":"content"}'
curl 'http://localhost:8001/students?page=1&page_size=10&class_name=A&sort=age%20desc,name'
```

Use `class_name` to match a class and `title` to match an exact title on both article lists. A blank value imposes no restriction. The count reflects matches before pagination. Sort options include `id, name, age, class_name` on students and `id, title, student_id` on articles. Each field supports both `asc` (default) and `desc`. Ascending ID breaks ties unless the request specifies how to sort IDs.

### Database options

Both services use `data.database` in `configs/config.yaml`. The sample sets `auto_migrate: true` to sync both tables at startup. A shared PostgreSQL transaction lock lets one instance at a time sync the schema. Set `auto_migrate` to `false` to skip this step. Omitting the option has the same effect. Set `debug: true` to inspect SQL during development. Leave it off in production since logs can include data values.

### 🛠️ Recommended Toolchain

The kratos-orz ecosystem ships focused utilities. The first entries target the Kratos and proto workflow; the rest are shared Go helpers. Set up each one as you need — each command stands on its own, most IDEs show a run button on the block so a click does the setup, and each repo link opens the complete docs.

#### `orzkratos-add-proto`

Scaffolds a fresh proto file in the api path, so a new endpoint starts from a prepared skeleton.

Repo: https://github.com/yylego/kratos-orz

```bash
go install github.com/yylego/kratos-orz/cmd/orzkratos-add-proto@latest
```

#### `orzkratos-srv-proto`

Syncs the service code onto the proto contract: adds method stubs, hides removed methods, and reorders to match.

Repo: https://github.com/yylego/kratos-orz

```bash
go install github.com/yylego/kratos-orz/cmd/orzkratos-srv-proto@latest
```

#### `protoc-gen-orzkratos-errors`

Generates Go errors helpers from proto enums, with status codes and nested wrapping.

Repo: https://github.com/yylego/kratos-errgen

```bash
go install github.com/yylego/kratos-errgen/cmd/protoc-gen-orzkratos-errors@latest
```

#### `wirekratos`

Run `wirekratos gen ./cmd/...` to generate Wire injectors in a Go workspace. Use `go generate ./...` to keep them up to date.

Repo: https://github.com/yylego/kratos-wire

```bash
go install github.com/yylego/kratos-wire/cmd/wirekratos@latest
```

#### `clang-format-batch`

Batch-formats proto and cpp sources in one shot.

Repo: https://github.com/yylego/clang-format

```bash
go install github.com/yylego/clang-format/cmd/clang-format-batch@latest
```

#### `depbump`

Upgrades module dependencies in a single pass, across the whole workspace if asked.

Repo: https://github.com/yylego/depbump

```bash
go install github.com/yylego/depbump/cmd/depbump@latest
```

#### `go-lint`

Wraps golangci-lint with auto-format, runs format plus static checks across modules.

Repo: https://github.com/yylego/go-lint

```bash
go install github.com/yylego/go-lint/cmd/go-lint@latest
```

#### `go-commit`

Automates git commits with Go formatting baked in.

Repo: https://github.com/yylego/go-commit

```bash
go install github.com/yylego/go-commit/cmd/go-commit@latest
```

#### `tago`

Manages git tags with semantic auto-increment, and handles the path prefix sub-module tags too.

Repo: https://github.com/yylego/tago

```bash
go install github.com/yylego/tago/cmd/tago@latest
```

### ⚡ Magic Command: `make orz`

The core feature - auto synchronization between proto files and service code:

```bash
make orz
```

**What it does:**

- ✅ New methods in proto → Auto generates service method stubs
- ✅ Deleted methods → Converts to unexported functions (preserves logic)
- ✅ Reordered methods → Auto rearranges service code to match proto sequence

**Workflow example:**

1. Add `CreateArticle` method to the proto file
2. Run `make orz`
3. Service generates `CreateArticle` method stub
4. Implement the business logic

## Upgrade & Sync Approach

This project is a multi-module repo: a root module plus two sub-modules (`demo1kratos`, `demo2kratos`). The root references the sub-modules, so a release runs in two rounds — tag the sub-modules first (with the path prefix, e.g. `demo1kratos/v0.0.X`), then bump the root onto the new sub-module versions and tag the root (`v0.0.X`).

**The release sequence follows from module references:** the root requires versioned `demo1kratos` / `demo2kratos` modules, and `changes/` compares those **published** versions against workspace code. Release and tag those modules; forks serve as demos, not imported modules, and need no tags. Source edits return to a zero diff (`✅ NO CHANGES`) once new sub-module versions are released, the root references those versions, and the reports are regenerated.

**Release and tag the source project.** Forks are standalone demos without module consumers; push completed changes without tags.

### Source-project Release Sequence

1. **Upgrade dependencies, tools and Go.** Choose current stable releases, update the `go` directive in `go.mod` as needed, and validate the resulting set of versions. Do not treat an old Go directive as a permanent constraint on upgrades.
2. **Regenerate artifacts.** Use the upgraded tools to refresh generated code (`wire`; `buf generate` when proto changes), keeping generated files in sync with the sources.
3. **Validate end to end.** Run the complete test suite and static checks (`go build ./...`, `go vet ./...`, `gofmt -l .`). **Compile and start the services, then test the APIs on this machine.** Proceed to the release rounds once these checks pass.
4. **Round 1 — release the sub-modules.** Commit the source changes and `changes/` reports **→ push → tag new versions** of `demo1kratos` / `demo2kratos` **→ push the tags**. The reports record this round's differences.
5. **Round 2 — release the root.** Update the root `go.mod` to the released sub-module versions → regenerate `changes/` (matching versions produce `✅ NO CHANGES`) → **edit root README / comments / docs as needed, without changing sub-module code** → **commit → push**, including the reports → tag the **root module** (`v0.0.X`) **→ push the tag**.

> **Each round uses the sequence "commit → push → tag → push tags".** Tags must reference commits that have reached the remote.

> **⛔ Keep sub-module code unchanged in round 2.** Round 1 tags (e.g. `demo1kratos@v0.0.6`) establish the baseline used in fork reports. Changing that code without a new release produces differences unrelated to the fork's feature. Subsequent sub-module changes must go through round 1 with new tags.

### Fork sync flow

**Principle:** a fork combines **the base and one feature**. When the base changes (e.g. a Kratos upgrade), adapt that feature to the new base instead of treating sync as a plain merge. Each fork focuses on a single feature (trace, gorm, zap, i18n, ...) and follows upstream upgrades. Main points:

- **Exclude tags when fetching upstream**: forks have no release tags.
- **Complete the merge before pushing.** Resolve conflicts → restore the fork's feature on the updated code → regenerate code → pass tests and checks → regenerate `changes/` → commit and push. **Do not push an unfinished merge with `MERGE_HEAD` present.**
- **Adapt the fork's feature when upstream changes.** Compare the upstream changes, including new APIs, and implement the fork's feature on that updated code; `changes/` records the intended differences.
- A fork **does not merge back upstream** — each stands as a standalone example.

The utilities above map onto each task: `depbump` handles dependencies, `tago` handles tags, `go-lint` handles format and checks. The exact sequence is best driven one step at a time, not scripted, so the flow adapts to each situation.

### Code Changes

The [changes/](./changes) section contains markdown files documenting code differences:

- [changes/demo1.md](./changes/demo1.md) - Demo1 changes compared to source
- [changes/demo2.md](./changes/demo2.md) - Demo2 changes compared to source
- [changes/aside.md](./changes/aside.md) - Aside modules and sibling projects

Tests auto-generate these files:

```bash
go test -v -run TestGenerateDemo1Changes # Generate demo1.md
go test -v -run TestGenerateDemo2Changes # Generate demo2.md
go test -v -run TestGenerateAsideChanges # Generate aside.md
```

**In source project:** Files show `✅ NO CHANGES` when the workspace matches the released sub-module versions; pending edits show diffs.

**In fork projects:** Files show code differences with syntax highlighting, making it simple to track customizations on GitHub.

## Project Structure

### Built-in Demos

Provides two demos to showcase the usage of various features:

- [demo1kratos](./demo1kratos) - Student CRUD microservice (simple Kratos example)
- [demo2kratos](./demo2kratos) - Article CRUD microservice (advanced features and integrations)

Both demos follow standard Kratos project structure with proto-first design, Wire DI, and gRPC/HTTP endpoints.

### Input Validation

The project demonstrates a two-stage validation pattern:

- **Service Stage** - Returns `ErrorBadParam` (HTTP 400) on invalid input, giving clients actionable feedback
- **Biz Stage** - Uses `must` assertions (panic on failure) as a safeguard. Since the service stage has done the validation, the biz stage is just a redundant check, so it uses simple assertions instead of returning verbose errors. This also ensures the biz module is self-protected — even if someone invokes it from a new context and forgets to validate inputs, the assertions catch it. Instead of scattering defensive checks throughout the code, assertions at the entrance make the module refuse to execute on invalid inputs, keeping the downstream logic clean and confident

### Data Access

Both demos use a shared PostgreSQL database via GORM. DSN parsing and connection failures return through `NewData` to the startup code.

<!-- TEMPLATE (EN) BEGIN: STANDARD PROJECT FOOTER -->
<!-- VERSION 2025-11-25 03:52:28.131064 +0000 UTC -->

## 📄 License

MIT License - see [LICENSE](LICENSE).

---

## 💬 Contact & Feedback

Contributions are welcome! Report bugs, suggest features, and contribute code:

- 🐛 **Mistake reports?** Open an issue on GitHub with reproduction steps
- 💡 **Fresh ideas?** Create an issue to discuss
- 📖 **Documentation confusing?** Report it so we can improve
- 🚀 **Need new features?** Share the use cases to help us understand requirements
- ⚡ **Performance issue?** Help us optimize through reporting slow operations
- 🔧 **Configuration problem?** Ask questions about complex setups
- 📢 **Follow project progress?** Watch the repo to get new releases and features
- 🌟 **Success stories?** Share how this package improved the workflow
- 💬 **Feedback?** We welcome suggestions and comments

---

## 🔧 Development

New code contributions, follow this process:

1. **Fork**: Fork the repo on GitHub (using the webpage UI).
2. **Clone**: Clone the forked project (`git clone https://github.com/yourname/repo-name.git`).
3. **Navigate**: Navigate to the cloned project (`cd repo-name`)
4. **Branch**: Create a feature branch (`git checkout -b feature/xxx`).
5. **Code**: Implement the changes, with tests on the main use cases
6. **Testing**: (Golang project) Ensure tests pass (`go test ./...`) and follow Go code style conventions
7. **Documentation**: Update documentation to support client-facing changes
8. **Stage**: Stage changes (`git add .`)
9. **Commit**: Commit changes (`git commit -m "Add feature xxx"`)
10. **Push**: Push to the branch (`git push origin feature/xxx`).
11. **PR**: Open a merge request on GitHub (on the GitHub webpage) with detailed description.

Please ensure tests pass and include relevant documentation updates.

---

## 🌟 Support

Welcome to contribute to this project via submitting merge requests and reporting issues.

**Project Support:**

- ⭐ **Give GitHub stars** if this project helps you
- 🤝 **Share with teammates** and (golang) programming friends
- 📝 **Write tech blogs** about development tools and workflows - we provide content writing support
- 🌟 **Join the ecosystem** - committed to supporting open source and the (golang) development scene

**Have Fun Coding with this package!** 🎉🎉🎉

<!-- TEMPLATE (EN) CLOSE: STANDARD PROJECT FOOTER -->
