# CLAUDE.md

Read `docs/knowledge-base.md` first: decisions, parsing rules, defects and plan.
Section 8 says where work stopped.

## Commands

```bash
make build   # ./scrip2go and ./script-auditor
make test    # go vet and go test
go test -v ./...         # shows skips: open defects, missing local files or planners
go test ./cmd/... -update        # re-record golden output; review the diff
```

## Layout

- `fountain/` is the only code that reads `.fountain` files
- `graph/` groups scenes into recording blocks
- `emit/` writes `.tjp`
- `cast/` applies cast files (aliases, group roles)
- `report/` builds the casting reports
- `internal/newfile/` writes output files without replacing any
- `cmd/scrip2go/` and `cmd/script-auditor/` are the commands

## Constraints

- Standard library only; `go.mod` stays at `go 1.22` unless newer features are needed
- This repository is public. Commit a third-party script only if its text may be
  redistributed, and note its source and license in `testdata/README.md`. Do not
  commit local paths or host names. Put unpublishable test scripts in
  `testdata/local/`, which is ignored
- A `.tjp` task allocates exactly one resource
- Only speaking characters count as in a scene
- When a defect is fixed, set `known: false` in its test and update the knowledge base
