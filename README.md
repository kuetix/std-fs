# std-fs

Kuetix engine package: small, single-purpose transitions (and thin workflows over them) for the local Unix/Linux filesystem.

## Transitions

| Class (`fs/<class>.<Method>`) | Methods |
|---|---|
| `file`   | `Read` `Write` `Append` `Create` `Exists` `Stat` `Delete` `Copy` `Move` `Touch` `Truncate` `Chmod` `Chown` |
| `dir`    | `List` `Create` `Remove` (recursive) `Glob` `Walk` `TempDir` |
| `path`   | `Join` `Base` `Dir` `Ext` `Clean` `Abs` (pure string helpers) |
| `link`   | `Symlink` `Hardlink` `Readlink` |
| `stream` | `ReadRange` (offset/length chunks, base64 + text) `WriteBase64` (binary / chunked write) `ReadLines` (windowed) `Tail` `AppendLine` |

`stream` reads never load the whole file, so large files can be consumed chunk by chunk
from a workflow by looping on `next_offset` / `next_line` until `eof`.

Modes are octal strings (`"0644"`; empty = default 0644 files / 0755 dirs).
Failures map to status codes: missing path → 404, exists → 409, permission → 403, bad input → 400, other → 500.

## Sandbox

Set `FS_ROOT=/some/dir` and every path is resolved *inside* that directory; `..` cannot escape it.
This is lexical confinement and does not follow symlinks that point outside the root. Without
`FS_ROOT`, workflows can touch anything the process can — set it for anything that handles untrusted input.

## Workflows

`@fs/read`, `write`, `append`, `exists`, `stat`, `delete`, `copy`, `move`, `touch`, `mkdir`, `list`,
`rmdir`, `glob`, `walk`, `tail`, `readlines`, `readrange`, `appendline` — each takes `$args.*`
and answers via `services/common/response`. Optional int args use `??default|int`.

```bash
make build && FS_ROOT=/tmp/sandbox runtime/bin/fs-pkg @fs/list   # args via Context in code; see workflow_integration_test.go
make test
```

After adding or renaming a transition method, run `kue update` to regenerate `modules/di.go`, `meta.go` and `modules.json`.
