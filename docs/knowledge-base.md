# Fountain tools: knowledge base

Authoritative reference for this repository. Last updated 2026-12-04.

## 1. Origin

Two earlier tools are being combined here:

- **scrip2go** turns a script into a recording estimate. Its code and tests are
  the starting point of this repository.
- **script-auditor** produced casting reports: roles, scenes and doubling. Its
  features are still to be ported.

scrip2go's parser began as a copy of script-auditor's, and the two drifted apart.

## 2. Decisions (2026-12-04)

- One repository, one Go module, one parser.
- **Only speaking characters count as in a scene.** A `(V.O.)` line is read as
  speech, so it counts.
- A `.tjp` task allocates one actor and lists the others in a comment. Support for
  several actors in the planners may come later.
- No third-party scripts in the repository. A full-length screenplay is used for
  local testing only, until a redistributable replacement exists.

## 3. Parsing rules (target behavior)

Section 6 lists where the code falls short.

| Element | Rule |
|---|---|
| Input | UTF-8, byte order mark ignored, any line length or a returned error |
| Title page | Skipped, following the Fountain specification |
| Scene heading | `INT`, `EXT`, `EST`, `I/E`, `INT/EXT`, `EXT/INT` followed by `.`, space or `/`; or `.` followed by a letter or digit. `#12#` numbers and `(CONT'D)` are separated from the header |
| Scene identity | A sequence number, never the header text |
| Before the first heading | Speech goes into a pre-scene, number 0 |
| Character cue | Blank line before, non-blank line after, upper case apart from extensions. `@` forces a cue, for names such as `McCLANE`. Trailing periods (`SAMMY JR.`) are valid |
| Not a cue | Transitions, shot headings, `!` forced action, and a blacklist matched on whole lines or defined prefixes, never substrings |
| Name | All extensions and the dual-dialogue `^` removed, in any order, including lower-case extensions |
| Dialogue | Runs to the next blank line; a line of two spaces keeps the speech open |
| Parentheticals | Kept apart from spoken text, including wrapped ones; never counted |
| Notes, boneyard, sections, synopses, page breaks | Never speech and never cues |
| Presence | A character is in a scene only if they speak in it |

## 4. Casting and scheduling model

### Casting reports (to be ported)

| Report | Contents |
|---|---|
| Roles | Words, speeches, share of dialogue, scene count per character |
| Scenes | Speakers in each scene |
| Doubling | Every pair with its shared scene count; zero means one actor can take both |

Aliases (a character at two ages, say) and group roles (`THE CROWD`) need input
from the user.

### Recording schedule

- A **principal** speaks in at least `-principal-scenes` scenes (default 5).
- Scenes with the same set of principals form a **block**. Blocks are ordered by
  first scene and chained linearly.
- A scene with no principal is a **solo scene**, depending on the nearest earlier
  principal scene.
- Effort per scene is `max(min_effort, words / words_per_hour)`, rounded to 0.1 h.
  Defaults: 150 words per hour, 0.25 h minimum.
- `-split-overdubs` splits mixed scenes into a principal task and an overdub task
  at 60% of the effort (rounded, not below the minimum). Later scenes depend on
  the principal task.
- Each task allocates the actor with the most scenes, ties broken by name.
- The result is an estimate for a producer to edit. The default start date is a
  placeholder.

Starting points for calibration (rules of thumb, not measured):

| Production | Words per studio hour |
|---|---|
| Single-voice narration | 250–300 |
| Experienced cast, light direction | 180–220 |
| Typical audio drama, two or three actors | 120–160 |
| Heavy direction or emotional material | 80–100 |
| Large ensemble, many takes | 60–80 |

Intended workflow: generate, review with `-inspect`, adjust efforts, plan in
`q28e`, add availability as `start` anchors, lock dates in `q28p`, then record
actual durations and use `q28e review` to recalibrate.

### Planner format limits

`q28e` and `q28p` read a subset of TaskJuggler syntax. One resource per task; a
second `allocate` line replaces the first in `q28p`. Quoted strings have no
escapes. TaskJuggler 3 compatibility is untested.

### Ideas, not built

Dependency groups from `# Act` headings, `# pp:recur` comments for recurring
sessions, an availability file that injects `start` anchors, and a file mapping
roles to actors.

## 5. Parser design

```text
fountain/            the only code that reads .fountain files
graph/               co-presence and recording blocks
emit/                .tjp output
report/              casting reports (to come)
cmd/scrip2go/
cmd/script-auditor/  (to come)
testdata/
```

The packages stay outside `internal/` so that other tools can import
`github.com/verkaro/fountain-tools/fountain`.

The current model keeps only names and a word total per scene, which cannot
produce the roles report. Proposed replacement, keeping each speech:

```go
type Script struct {
    Scenes []*Scene // number 0, if present, is the pre-scene
}

type Scene struct {
    Number       int
    Header       string
    SourceNumber string // from #12#
    Speeches     []Speech
}

type Speech struct {
    Character  string   // cleaned name
    Extensions []string // V.O., CONT'D, ...
    Dual       bool
    Lines      []Line   // each marked spoken or parenthetical
    SourceLine int
}

func Parse(r io.Reader) (*Script, error)
func (s *Scene) Speakers() []string // sorted, derived from Speeches
func (s Speech) Words() int         // spoken lines only
```

Aliases and actor assignments belong above the parser, which reports names as
written.

## 6. Known defects

Each open parser or ID defect is a skipped test. `go test -v ./...` shows what it
gets and what it should get.

| ID | Open defect |
|---|---|
| E3 | Resource IDs collide: `DR. LEE` and `DR LEE`; names in non-Latin scripts all become `actor_unknown`; accented letters are dropped |
| P3 | Parentheticals are counted as spoken words |
| P6 | Blacklist matches substrings: `SLATER`, `MONTAGUE`, `SUPERMAN` are lost |
| P7 | Cues rejected: trailing period, `@` forced names, lower-case extensions |
| P9 | `^` after an extension leaves the extension in the name |
| P10 | A byte order mark hides a first-line scene heading |
| F1 | Boneyard text is parsed |
| F2 | Notes are counted as words |
| F3 | Section headings and page breaks can become characters |
| F4 | Scene numbers stay in the header |
| F6 | `!` forced action can become a character |
| F7 | A two-space line ends the speech |
| F8 | The title page is guessed from `Key: value` lines (no test yet) |

Fixed here: E1 (planners rejected tasks with several actors) and E2 (quotes or
backslashes made strings unparsable).

Handled correctly and kept under test: presence once per scene (P1), long lines
returning an error (P2), speech before the first heading (P4), repeated headers
(P5), upper-case action without a preceding blank line (P8), `(CONT'D)` headings
(F5).

### Requirements for the casting reports

The old script-auditor failed these; the port should not.

- Count shared scenes once per scene. `graph.BuildGraph` records only whether two
  actors meet, so it needs counts.
- Identify scenes by number.
- Give output a stable order, including ties.
- Exit non-zero for an unknown report name or a failed write.
- Do not silently overwrite files in the current directory.
- Call the count of dialogue blocks "speeches".

## 7. Plan

### Phase 0: one home

- [x] Repository and module, seeded from scrip2go
- [x] Parsing rules as tests, with open defects skipped
- [x] Hand-counted expectations for the stress script

### Phase 1: correct output

- [x] E1, E2, with an optional check against installed planners
- [ ] New parser model
- [ ] P3, P6, P7, P9, P10, F2, F3, F6
- [ ] E3

### Phase 2: casting reports

- [ ] Roles, scenes and doubling on the shared parser
- [ ] A doubling view showing candidates only

### Phase 3: coverage and casting data

- [ ] F1, F4, F7, F8
- [ ] Aliases and group-role exclusion
- [ ] Role-to-actor mapping input

### Phase 4: tidy up

- [ ] A full user manual
- [ ] Decide whether to rebuild the old SQL report script and network viewer
- [ ] A redistributable full-length test script, so a fresh clone has that coverage
