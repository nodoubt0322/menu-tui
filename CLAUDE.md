# Agent Instructions

## Codex Model Routing

Default:

- Use `gpt-5.5` as the main coordinator for planning, architecture, debugging decisions, implementation ownership, verification strategy, and final review.

Use Spark only when explicitly requested:

- Use `spark_scout` for read-only fuzzy code path mapping, impacted-file discovery, and evidence gathering. Do not use it for a simple one-shot `rg` keyword, filename, or symbol search.
- Use `spark_writer` for scoped implementation work when Spark should produce most of the diff before `gpt-5.5` review.
- Use Spark for output-heavy, low-risk summaries, translations, release notes, and doc drafts only when source truth already exists.

Spark constraints:

- `spark_scout` must remain read-only.
- `spark_writer` may edit files for the exact requested scoped change, but its edits are provisional until reviewed by `gpt-5.5`.
- For higher-risk or complex changes, `gpt-5.5` must first define or approve the intended contract before `spark_writer` implements.
- In this project, the generic higher-risk categories include command execution semantics, shell parsing and `shell: true` behavior, argv safety, confirm prompts, placeholder interpolation, config schema and validation, config file writes, path expansion, Bubble Tea model/update flow, terminal input handling, theme persistence, public YAML contract, production dependencies, architecture-level changes, and broad cross-package refactors.
- Spark must not make final decisions for architecture, security, public contracts, data persistence, identity, authorization, shared state, root cause, verification, commit-readiness, or release-readiness.
- Spark must stop and return control to `gpt-5.5` if the agreed scope is unclear, the diff grows beyond the requested change, tests fail for unclear reasons, or implementation reveals an unapproved design choice.

Quality gate:

- Any Spark output that affects implementation must be reviewed by the main `gpt-5.5` thread before commit or completion.
- After `spark_writer` edits files, `gpt-5.5` must review the resulting `git diff`, make required corrections, and run the appropriate verification command.

## Project Overview

Go Bubble Tea terminal command launcher configured by YAML.

## Development Conventions

- Use `go test ./...` for verification after code changes.
- Use `go build ./cmd/menu` when CLI build behavior changes.
- Preserve the YAML config contract documented in `README.md` unless the task explicitly changes it.
- Treat command execution, shell handling, and config writes as high-risk behavior.
