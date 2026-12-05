# Vulcan Go CLI framing

Goal: a Go CLI that exposes most of the catalogued local tools so any agent, human, or harness can discover and run them.

## Workspace

All code and project files live in this repo only:

- GitHub: https://github.com/praneethravuri/vulcan (default branch `main`)
- Local checkout: `/Users/praneethravuri/projects/vulcan`

Do not put implementation outside that tree. Module path: `github.com/praneethravuri/vulcan`. Binary name: `vu`.

Smallest useful product: one binary with a machine-readable tool registry, agent meta commands (`list`, `search`, `describe`, `run`), and a first wave of pure-Go tools that prove the loop.

## Definition of done (falsifiable)

1. `vu --help` and `vu list --json` work from a built binary.
2. `vu list --json` returns every catalogued tool id (547) with name, category, description, and `status` (`implemented` or `stub`).
3. At least one tool per high-value category below runs end to end on real input and writes real output (not a mock).
4. `go test ./...` passes. A scripted smoke check exercises `list`, `describe`, and each implemented tool.
5. README documents install, human usage, and agent JSON usage.

## Scope

Source catalog: `/cursor/stores/self/docs/vulcan-catalog.md` (547 unique tools, 12 categories). Use ids, names, descriptions, and categories from that inventory only.

| Wave | Categories (priority) | Why first |
| --- | --- | --- |
| 0 | CLI scaffold, registry, meta commands | Unblocks every later tool |
| 1 | Text, Data, Developer, Utilities, Security (pure Go) | No CGO. High agent value |
| 2 | Images, Design helpers that use stdlib/`image` | Common local pipelines |
| 3 | PDF, Files archives | Heavier deps |
| 4 | Media (audio/video) | Stdlib WAV/GIF first; mark ffmpeg-backed ids as stubs |

"Most tools" means the registry always lists all 547. Implementation fills in by wave. Stub tools return a structured error with the planned status, never a silent no-op.

Rough size (inferred from catalog): ~300 pure-Go-friendly tools in waves 1 to 2, ~150 that need heavier deps, ~40 media that may shell out.

## Rigor

High for the CLI contract and registry. Medium for individual tools until a category has a shared test harness. One-way door is the public CLI surface (`vu`, JSON shapes, tool ids). Tool bodies are reversible.

## Library pick (Context7)

Compared three CLI stacks via Context7 resolve + docs.

| Library | Context7 ID | Benchmark | Snippets | Fit |
| --- | --- | --- | --- | --- |
| Cobra | `/spf13/cobra` | 68.01 | 441 | Nested commands, completions, package-per-subcommand layout for large apps |
| Fang | `/charmbracelet/fang` | 80.3 | 216 | Batteries on top of Cobra: styled help/errors, version, man, completions |
| Kong | `/alecthomas/kong` | 78.19 | 789 | Struct-tagged trees. Awkward for hundreds of generated tools |
| urfave/cli | `/urfave/cli` | 73.14 | 965 | Solid, less ecosystem for this shape |

**Choice: Cobra + Fang.**

Reasons grounded in Context7 docs:

- Cobra documents organizing large CLIs with nested packages and `AddCommand` (user guide).
- Built-in shell completion and flag completion registration.
- Fang wraps `*cobra.Command` and adds `--version`, hidden `man`, styled help/errors, and keeps Cobra completions unless disabled.

Kong loses for this product. A hand-written or generated 547-field struct tree fights a data-driven registry. Cobra lets a generator register commands from a catalog table.

Domain libraries (imaging, PDF, zip) stay undecided until each wave. Resolve them with Context7 before writing that category.

## Public shape (draft)

```text
vu list [--category text] [--status implemented] [--json]
vu search <query> [--json]
vu describe <tool-id> [--json]
vu run <tool-id> [flags] [args...]
vu <category> <tool> ...   # human sugar over the same registry
```

Global flags: `--json`, `--quiet`, stdin/stdout file conventions documented once.

Tool ids are stable kebab-case slugs from the catalog (`json-formatter`, `image-compress`).

## Core types

```go
type ToolStatus string // implemented | stub

type Tool struct {
    ID          string
    Name        string
    Category    string
    Description string
    Status      ToolStatus
    Run         func(ctx context.Context, in Input) (Output, error) // nil if stub
}
```

One registry map. Meta commands read it. Category commands are views over it. No parallel catalogs.

## Code layout

Implemented tools use one Go file per tool id under `internal/tools/<category>/`. Package `Register` lives in `register.go`. Shared helpers stay in small sibling files (`jsonutil.go`, `image_io.go`, `transform.go`).

Waves 0 to 3 are implemented. Wave 4 ships stdlib WAV/GIF tools; video and codec tools stay stubs.

## CLI contract notes

- `--json` writes only `vu.v1` on stdout for success and failure. Fang styled stderr is suppressed in that mode.
- Unknown `describe` targets exit non-zero with `error.code=not_found`.
- Cobra usage and flag parse errors in `--json` mode emit `error.code=usage`.
- Zero generator sizes error. UUID version must be 4.

## Designed workflow (for the implementation worker)

1. Work only under `/Users/praneethravuri/projects/vulcan` (clone of `github.com/praneethravuri/vulcan`, branch `main`). Cobra+Fang root, CI test job.
2. Build lever: generate `internal/catalog/tools.json` + Go registry stubs from the tools catalog.
3. Verification harness: `scripts/smoke.sh` against the binary (baseline empty then grow). Prefer `VU_BIN` when offline.
4. Implement tools as one file per id. Keep stubs honest.
5. Expand remaining wave-4 media stubs if needed.

## Open choices (proceeded without blocking)

- Binary name: `vu` (Vulcan). Module: `github.com/praneethravuri/vulcan`.
- JSON schema version field: `vu.v1` in every `--json` envelope.
- Stubs stay in the binary so agents can discover coverage without a second catalog.

## Handoff

Implementation runs in `https://github.com/praneethravuri/vulcan` with the local tree at `/Users/praneethravuri/projects/vulcan`. Framing and catalog for agents live under the Project store `docs/` until copied into that repo by the implementation worker.
