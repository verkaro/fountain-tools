# fountain-tools

Tools for planning audio drama production from [Fountain](https://fountain.io)
scripts, sharing one parser.

| Command | State |
|---|---|
| `scrip2go` | Turns a script into a `.tjp` recording estimate |
| `script-auditor` | Casting reports: roles, scenes and doubling, as CSV |

Check the cast list (`scrip2go -inspect`, or the `roles` report) before relying
on either: some upper-case action can still look like a character cue
([parsing rules](docs/knowledge-base.md#3-parsing-rules)).

## Build

```bash
make build   # builds ./scrip2go and ./script-auditor
make test
```

Requires Go 1.22 or later. No external dependencies.

The [user manual](docs/manual.md) covers both commands, the cast file and how a
script is read.

## scrip2go

```bash
./scrip2go -inspect script.fountain          # review what was parsed
./scrip2go -o show.tjp script.fountain       # write the schedule
```

Flags go before the script name.

| Flag | Default | Meaning |
|---|---|---|
| `-o` | `<script name>.tjp` | Output path; an existing file is not replaced |
| `-start-date` | `2026-01-01` | Project start date; replace the placeholder |
| `-principal-scenes` | `5` | Scenes needed to count as a principal |
| `-words-per-hour` | `150` | Spoken words per studio hour |
| `-min-effort` | `0.25` | Minimum hours per scene task |
| `-split-overdubs` | off | Separate tasks for principals and overdubs |
| `-cast` | none | [Cast file](#cast-file) with aliases and group roles |
| `-inspect` | off | Print the analysis and write nothing |
| `-v` | off | Print weights and block assignments to stderr |

Each task allocates **one** actor, the one with the most scenes. Others needed in
the room are listed in a `# also requires:` comment, so a planner's load figures
leave them out. The load summary comment at the end of the file includes
everyone.

The result is an estimate to review and edit, not an optimized schedule.

## script-auditor

```bash
./script-auditor script.fountain                              # roles
./script-auditor -report scenes script.fountain
./script-auditor -report candidates -o doubling.csv script.fountain
```

| Report | One row per |
|---|---|
| `roles` | Character: words, speeches, share of dialogue, scenes |
| `scenes` | Scene: speakers, cast size, words, group roles |
| `doubling` | Pair of characters: shared scenes, whether one actor can take both |
| `candidates` | Pair that can double, with the size of each part |

| Flag | Default | Meaning |
|---|---|---|
| `-report` | `roles` | Which report to write |
| `-o` | standard output | Output file; an existing file is not replaced |
| `-cast` | none | [Cast file](#cast-file) with aliases and group roles |

Flags go before the script name; `-` reads the script from standard input. Only
speaking characters count as being in a scene.

## Cast file

A script can't say that two names are one part, or that a name is a crowd. Both
commands read this from a file given with `-cast`:

```text
# The same part at two ages.
YOUNG EDWARD = EDWARD
group: THE CROWD
```

Names are written as the `roles` report prints them. A group role is not cast:
it has no row among the roles, no doubling pairs and no part in forming
recording blocks, but its words still count towards studio time. Where nobody
but a group speaks, the schedule books the group. Details are in the
[knowledge base](docs/knowledge-base.md#cast-file).

## License

MIT. See [LICENSE](LICENSE). The test script `testdata/hamlet.fountain` comes
from elsewhere; see [testdata/README.md](testdata/README.md#hamlet).
