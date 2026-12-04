# fountain-tools

Tools for planning audio drama production from [Fountain](https://fountain.io)
scripts, sharing one parser.

| Command | State |
|---|---|
| `scrip2go` | Turns a script into a `.tjp` recording estimate |
| casting reports (roles, scenes, doubling) | Not ported yet |

The parser still gets some input wrong. Check the cast list from `-inspect`
before relying on a schedule; known defects are listed in the
[knowledge base](docs/knowledge-base.md#6-known-defects).

## Build

```bash
make build   # builds ./scrip2go
make test
```

Requires Go 1.22 or later. No external dependencies.

## scrip2go

```bash
./scrip2go -inspect script.fountain          # review what was parsed
./scrip2go -o show.tjp script.fountain       # write the schedule
```

Flags go before the script name.

| Flag | Default | Meaning |
|---|---|---|
| `-o` | `<script name>.tjp` | Output path |
| `-start-date` | `2026-01-01` | Project start date; replace the placeholder |
| `-principal-scenes` | `5` | Scenes needed to count as a principal |
| `-words-per-hour` | `150` | Spoken words per studio hour |
| `-min-effort` | `0.25` | Minimum hours per scene task |
| `-split-overdubs` | off | Separate tasks for principals and overdubs |
| `-inspect` | off | Print the analysis and write nothing |
| `-v` | off | Print weights and block assignments to stderr |

Each task allocates **one** actor, the one with the most scenes. Others needed in
the room are listed in a `# also requires:` comment, so a planner's load figures
leave them out. The load summary comment at the end of the file includes
everyone.

The result is an estimate to review and edit, not an optimized schedule.

## License

MIT. See [LICENSE](LICENSE).
