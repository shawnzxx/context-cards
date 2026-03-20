# context-cards

Small CLI that loads YAML **context cards** from `.agentic/context-cards/`, filters them by **tags**, sorts by **priority** (`invariant` first, then `important`), and prints a single block of text you can paste into an AI session.

## Requirements

- [Go](https://go.dev/dl/) **1.25+** (see `go.mod`)

## Run from source (macOS / project root)

Install dependencies (first run may download modules):

```bash
cd /path/to/context-cards
go mod download
```

**Required:** pass at least one tag with `-tags` (comma-separated, spaces trimmed):

```bash
go run ./cmd/contextbuilder -tags=security,logging
```

Example output (abbreviated; your card content may differ):

```text
### [System Environment Context Loaded]
在执行本次任务时，你必须严格遵守以下系统上下文约束：

🔴 [绝对红线 - auth_core_invariants]
1. 密码加密必须且只能使用 `internal/crypto.LegacyHash()` 函数，绝对禁止擅自引入 bcrypt 等新库，否则将导致存量用户无法登录。
2. 在任何错误处理、日志记录中，绝对禁止打印含有 `password`、`token` 字段的明文变量。

🟡 [重要规范 - logging_guidelines]
1. 统一使用 `go.uber.org/zap` 库，禁止使用标准库 `log`。
2. 日志必须是结构化的，所有业务日志必须携带 `trace_id` 字段。

------------------------------------------
```

If you omit `-tags`, the program exits with an error:

```bash
go run ./cmd/contextbuilder
```

```text
2026/03/20 18:55:56 Please provide tags, e.g., -tags=security,logging
exit status 1
```

### Optional flags

| Flag   | Default                         | Description                                      |
|--------|---------------------------------|--------------------------------------------------|
| `-tags` | _(required)_                    | Comma-separated tags to match card `tags`        |
| `-dir`  | `.agentic/context-cards`        | Directory containing `*.yaml` context cards      |

Custom directory example:

```bash
go run ./cmd/contextbuilder -tags=security -dir=/absolute/path/to/cards
```

### Build a binary

```bash
go build -o contextbuilder ./cmd/contextbuilder
./contextbuilder -tags=security,logging
```

Save output to a file:

```bash
go run ./cmd/contextbuilder -tags=security,logging > current_context.txt
```

## Context card format (YAML)

Each file under `.agentic/context-cards/` should be a `.yaml` file with:

| Field        | Description |
|--------------|-------------|
| `id`         | Stable identifier |
| `tags`       | List of strings; a card is included if **any** tag matches `-tags` |
| `priority`   | `invariant`, `important`, or `helpful` (`invariant` and `important` are rendered in the output today) |
| `load_when`  | Human-readable hint for when to load this card |
| `content`    | Multi-line body (markdown-friendly) |

Workspace YAML validation (VS Code / Cursor) is configured in `.vscode/settings.json` via `schemas/context-card.schema.json`.

## Layout

```text
.
├── cmd/contextbuilder/   # CLI entrypoint
├── .agentic/context-cards/  # Example context cards (*.yaml)
├── schemas/              # JSON Schema for editor validation
└── go.mod
```

## License

Add a license if you publish this repository.
