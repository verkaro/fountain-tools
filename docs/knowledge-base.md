# Fountain tools: knowledge base

Authoritative reference for this repository. Last updated 2026-12-04.

## 1. Origin

Two earlier tools are being combined here:

- **scrip2go** turns a script into a recording estimate. Its code and tests are
  the starting point of this repository.
- **script-auditor** produced casting reports: roles, scenes and doubling. They
  are rebuilt here on the shared parser.

scrip2go's parser began as a copy of script-auditor's, and the two drifted apart.

## 2. Decisions (2026-12-04)

- One repository, one Go module, one parser.
- **Only speaking characters count as in a scene.** A `(V.O.)` line is read as
  speech, so it counts.
- A `.tjp` task allocates one actor and lists the others in a comment. Support for
  several actors in the planners may come later.
- A third-party script is committed only if its text may be redistributed, with
  its source and license noted in `testdata/README.md`. The full-length test
  script is a *Hamlet* converted from Standard Ebooks. Other full-length scripts
  are used for local testing only.
- Tests do not quote Open Source Shakespeare's figures, which are CC BY-NC 4.0.
  Committed tests record what these tools read.
- Aliases and group roles are given in a cast file (section 4).
- script-auditor's SQL report script and network viewer are not rebuilt. The
  `candidates` report answers the doubling question.
- Role-to-actor mapping: the input format is undecided. Only the hook exists.

## 3. Parsing rules

Each rule is under test in `fountain/`. Section 6 lists what is still open.

| Element | Rule |
|---|---|
| Input | UTF-8, byte order mark ignored, any line length or a returned error |
| Title page | Skipped, following the Fountain specification: the script opens with `Key: value`, or with a key whose value is indented below it, and the page ends at the first blank line (or an unindented scene heading). A line of two spaces inside an indented value does not end it. Blank lines before it are allowed |
| Scene heading | A line with a blank line before it (or first in the file, or straight after the title page) that starts `INT`, `EXT`, `EST`, `I/E`, `INT/EXT`, `EXT/INT` followed by `.`, space or `/`; or `.` followed by a letter or digit in any alphabet. `#12#` numbers and `(CONT'D)`, with a straight or typographic apostrophe, are separated from the header. The blank line that the specification also wants after a heading is not required, so that a heading with action straight below it still starts its scene |
| Scene identity | A sequence number, never the header text |
| Before the first heading | Speech goes into a pre-scene, number 0 |
| Character cue | Blank line before, non-blank line after, upper case apart from extensions, with at least one letter and no more than 50 bytes. `@` forces a cue, for names such as `McCLANE`, and skips these tests and the exclusions below. A trailing period (`SAMMY JR.`) is valid; an ellipsis is not |
| Not a cue | Transitions, shot headings, `!` forced action, lines starting `>`, lines ending `:`, lines naming two people with `AND` or `&`, and a blacklist matched on whole lines or defined prefixes, never substrings |
| Name | All extensions and the dual-dialogue `^` removed, in any order, including lower-case extensions |
| Dialogue | Runs to the next blank line, so a line in it that looks like a heading is speech; a line of exactly two spaces keeps the speech open; other whitespace-only lines are blank |
| Parentheticals | Kept apart from spoken text, including wrapped ones; never counted. A line with speech beside the parentheses, or a parenthesis never closed, is all speech |
| Notes, boneyard | Removed before anything else is read. A line they leave empty neither ends a speech nor counts as blank. A note cannot cross an empty line (two spaces keep it going). An unclosed `/*` or `[[` is ordinary text, so that nothing is silently lost |
| Sections, synopses, page breaks | Any line starting `#` or `=` is dropped, even inside a speech, which continues |
| Presence | A character is in a scene only if they speak in it |

Limits that follow from these rules:

- An upper-case line such as `ONE WEEK LATER` or `THE DOOR SLAMS.`, with a blank
  line before and text straight after, is read as a cue.
- An aside inside a spoken line, as in `(aside) Hi.`, is counted.
- A shared cue such as `ANNA / BEN` is read as one name, and a cast file cannot
  split it.

## 4. Casting and scheduling model

### Casting reports

`script-auditor -report <name>` writes one report as CSV.

| Report | Contents |
|---|---|
| `roles` (default) | Words, speeches, share of dialogue and scene count per character; most words first, ties by name |
| `scenes` | Every scene with its speakers (separated by `; `), cast size, words and group roles |
| `doubling` | Every pair with its shared scene count; zero means one actor can take both |
| `candidates` | Only the pairs with no shared scene, with each part's words and scenes |

The command writes to standard output, or with `-o` to a new file; it never
replaces a file. It exits non-zero for an unknown report or a failed write. The
old tool's `all` report, which wrote three files into the current directory, was
not carried over.

Doubling looks only at shared scenes. It does not consider whether two voices are
too alike, or a quick change between neighboring scenes.

### Cast file

Both commands take `-cast <file>`, with one decision on each line:

```text
# The same part at two ages.
YOUNG EDWARD = EDWARD
group: THE CROWD
```

- `ALIAS = NAME` counts the alias as that character everywhere.
- `group: NAME` marks a group role. It has no row in `roles`, is in no doubling
  pair and never counts as a principal. Its words still count: in scene words, in
  recording effort, and in the total behind each share, so shares then add up to
  less than 100.
- A scene where only group roles speak still needs recording. Its task books the
  group as the resource, since every task allocates one. Elsewhere a group is
  only noted in a comment.
- Names match exactly. Aliases are applied first, so a group is named as the
  alias target.
- `#` starts a comment only at the start of a line (`GUARD #2` is a name).
- Contradictions are errors: a self-alias, two targets for one alias, a chain of
  aliases, or a group line naming an alias. Names that look mistyped are warnings.

### Role-to-actor mapping

Not built: no input format is decided. `emit.TJPOptions.Performer` is where it
plugs in. It names the actor who voices a role; roles with one performer share a
resource. Blocks, principals and the load summary still go by role, so a real
feature needs more than a file reader.

### Recording schedule

- A **principal** speaks in at least `-principal-scenes` scenes (default 5).
- Scenes with the same set of principals form a **block**. Blocks are ordered by
  first scene and chained linearly.
- A scene with no principal is a **solo scene**, depending on the nearest earlier
  principal scene.
- Effort per scene is `max(min_effort, words / words_per_hour)`, rounded to 0.1 h.
  Defaults: 150 words per hour, 0.25 h minimum.
- `-split-overdubs` splits mixed scenes into a principal task and an overdub task
  at 60% of the effort (not below the minimum, then rounded to 0.1 h). Inspection
  totals and task counts include the overdub tasks. Later scenes depend on
  the principal task.
- Each task allocates the actor with the most scenes, ties broken by name.
- Group roles are left out of all of the above except effort (see the cast file).
- The result is an estimate for a producer to edit. The default start date is a
  placeholder.
- `scrip2go` never replaces a file, so that edits are not lost.
- It rejects a start date not written as `YYYY-MM-DD`, words per hour not above
  zero, a minimum effort under 0.1 and a principal threshold under 1.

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

Identifiers must be ASCII, though quoted strings and comments may hold any
UTF-8. Both planners accept a repeated resource ID without complaint, so the
emitter has to keep them unique. A resource ID is the name in lower case with
spaces as `_`, accents removed and punctuation dropped, cut to 40 characters. A
name that cannot be written in ASCII gets `actor_` and a hash. Where two names
would share an ID, the later one in name order is numbered (`dr_lee_2`).

### Ideas, not built

Dependency groups from `# Act` headings, `# pp:recur` comments for recurring
sessions, an availability file that injects `start` anchors, and a file mapping
roles to actors.

## 5. Parser design

```text
fountain/            the only code that reads .fountain files
graph/               co-presence and recording blocks
emit/                .tjp output
cast/                aliases and group roles, applied to a parsed script
report/              casting reports
internal/newfile/    writes output files without replacing any
cmd/scrip2go/
cmd/script-auditor/
testdata/
```

The library packages stay outside `internal/` so that other tools can import
`github.com/verkaro/fountain-tools/fountain`. `internal/newfile` serves only the
commands.

The model keeps each speech, which the roles report needs:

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
    Group      bool     // a group role; never set by Parse
    Lines      []Line   // each marked spoken or parenthetical
    SourceLine int
}

func Parse(r io.Reader) (*Script, error)
func (s *Script) Characters() []string // sorted, without group roles
func (s *Scene) Speakers() []string    // sorted, derived from Speeches, without group roles
func (s *Scene) Groups() []string      // the group roles speaking
func (s *Scene) Words() int            // group roles included
func (s Speech) Words() int            // spoken lines only
```

Aliases and actor assignments belong above the parser, which reports names as
written. `cast.Rules.Apply` returns a changed copy of a `Script`.

Both commands have golden tests of what they write. After an intended change, run
`go test ./cmd/... -update` and review the difference.

## 6. Known defects

A new defect goes in as a skipped test, so that `go test -v ./...` shows what it
gets and what it should get. None is open.

Fixed here: E1 (planners rejected tasks with several actors), E2 (quotes or
backslashes made strings unparsable), E3 (resource IDs collided, and non-Latin
names all became `actor_unknown`), P3 (parentheticals counted), P6 (blacklist
matched substrings), P7 (trailing period, `@` and lower-case extensions
rejected), P9 (`^` after an extension), P10 (byte order mark), F1 (boneyard), F2
(notes counted), F3 (sections and page breaks as characters), F4 (scene numbers
in headers), F6 (forced action as a character), F7 (two-space line), F8 (guessed
title page), F9 (forced headings starting with a non-ASCII letter), F10
(`(CONT’D)` left in the heading) and F11 (a speech line starting like a heading
ended the speech).

Handled correctly and kept under test: presence once per scene (P1), long lines
returning an error (P2), speech before the first heading (P4), repeated headers
(P5), upper-case action without a preceding blank line (P8), `(CONT'D)` headings
(F5).

### Requirements for the casting reports

The old script-auditor failed these. The port meets them, under test.

- Count shared scenes once per scene (`graph.BuildGraph` holds the counts).
- Identify scenes by number.
- Give output a stable order, including ties.
- Exit non-zero for an unknown report name or a failed write.
- Do not silently overwrite files.
- Call the count of dialogue blocks "speeches".

## 7. Plan

### Phase 0: one home

- [x] Repository and module, seeded from scrip2go
- [x] Parsing rules as tests, with open defects skipped
- [x] Hand-counted expectations for the stress script

### Phase 1: correct output

- [x] E1, E2, with an optional check against installed planners
- [x] New parser model, with golden tests of the command
- [x] P3, P6, P7, P9, P10, F2, F3, F6
- [x] E3

### Phase 2: casting reports

- [x] Roles, scenes and doubling on the shared parser
- [x] A doubling view showing candidates only

### Phase 3: coverage and casting data

- [x] F1, F4, F7, F8
- [x] Aliases and group-role exclusion
- [x] F9, F10
- [x] F11
- [ ] Role-to-actor mapping input (hook only; format undecided)

### Phase 4: tidy up

- [x] A full user manual (`docs/manual.md`)
- [x] Decide whether to rebuild the old SQL report script and network viewer
      (no)
- [x] A redistributable full-length test script, so a fresh clone has that
      coverage (`testdata/hamlet.fountain`)

### Test script candidates (researched 2026-12-04)

| Candidate | Licence as stated by its source | Trial parse and notes |
|---|---|---|
| [Barrier_15 episode 1](https://github.com/Barrier15/Scripts) | "Creative Commons Attribution-ShareAlike 4.0 International License" | Native Fountain. 27 speaking roles, 115 scenes, about 10,200 spoken words; no junk names seen. No published counts to check against |
| Hamlet, converted here from [Standard Ebooks](https://standardebooks.org/ebooks/william-shakespeare/hamlet) | Their work: "dedicated to the public domain via the CC0 1.0 Universal Public Domain Dedication"; the text "is thought to be free of copyright restrictions in the United States" | **Adopted.** Needs a conversion. [Open Source Shakespeare](https://www.opensourceshakespeare.org/views/plays/characters/chardisplay.php?WorkID=hamlet) publishes speech counts to compare; its data is CC BY-NC 4.0 |
| [Hamlet in red-yarn-reader](https://github.com/kyefox/red-yarn-reader), converted from the same edition | No licence on the repository | 39 names, including joint ones such as `A / B`; 20 scenes. 13 of 18 speech counts match Open Source Shakespeare exactly |
| [PlayShakespeare.com-Fountain](https://github.com/severdia/PlayShakespeare.com-Fountain) | "GFDL License 1.3" (in the file) | Acts and scenes are sections, so the play reads as one scene; `^5`-style markers count as words |
| [fountain.io samples](https://fountain.io/syntax/) | None stated for the samples | Only Big Fish is full length |

## 8. Where things stand

As of 2026-12-04. Update this section as items close.

Phases 0–2 are done, Phase 3 apart from role-to-actor mapping, and the
full-length test script and user manual of Phase 4. All tests pass, and no defect
is open. The work is in three pull requests, none merged, and review has been put
off for now.

### Waiting on review

Remove this subsection once the pull requests are merged.

| Pull request | Branch, into | Commits | Contents |
|---|---|---|---|
| [#1](https://github.com/verkaro/fountain-tools/pull/1) | `shared-parser` into `main` | 9 | Shared parser, schedule fixes, casting reports, cast files, *Hamlet* |
| [#2](https://github.com/verkaro/fountain-tools/pull/2) | `user-manual` into `shared-parser` | 1 | User manual |
| [#3](https://github.com/verkaro/fountain-tools/pull/3) | `option-fixes` into `user-manual` | 6 | Four fixes, and these notes |

Merge in that order with merge commits, not squashed or rebased, since each
branch builds on the one before. After each merge, change the base of the next
pull request to `main` and check that it still shows the number of commits above.

Until #3 is merged, `main` and the lower branches hold older versions of this file
and of the manual.

#### What to look at

In #1, most of the changed lines are *Hamlet* and golden files.

- [ ] **Parsing rules** (section 3, `fountain/`), including the limits listed
      there, against the way your scripts are written.
- [ ] **Third-party text.** `testdata/hamlet.fountain` is not under the MIT
      license; its terms are in `testdata/README.md`. The rule that allows it is
      in section 2 and `CLAUDE.md`.
- [ ] **Casting and scheduling** (section 4): the reports, the cast file and how
      resource IDs are made.
- [ ] **User manual** (`docs/manual.md`, #2 as changed by #3). Its words-per-hour
      table is rules of thumb, not measurements.
- [ ] **Scene headings** (#3) now need a blank line before them. Where one is
      missing, the scene silently joins the one before. Compare scene counts from
      `script-auditor -report scenes` on your own scripts.
- [ ] **Existing files** (#3): `scrip2go` no longer replaces one, and has no flag
      to force it. Anything that regenerates a `.tjp` has to remove it first or
      name another.
- [ ] **Split overdubs** (#3): task counts and `-inspect` totals now include the
      overdub tasks, and an overdub at the default minimum is `0.3h`, not `0.2h`.
      Local golden files of split runs need recording again.

#### Choices made during the work, open to change

- [ ] A scene where only a group speaks books the group. Leaving such a task
      without a resource would also work in both planners, but breaks the rule
      that a task allocates exactly one.
- [ ] A cue followed only by a parenthetical, such as `(gasps)`, counts as
      speaking in the scene, with no words.
- [ ] The Fountain specification also wants a blank line after a scene heading.
      It is not required here, so that action straight below a heading is
      harmless.
- [ ] `-min-effort` must be at least 0.1, and `-principal-scenes` at least 1.
- [ ] In *Hamlet*, a shared speech is dual dialogue, so its words count for each
      speaker; a speech resumed after a stage direction counts twice as a speech;
      and, with no cast file, `ALL` and `DANES` are counted as characters.

#### How far it has been checked

- Nothing has had a human review. The repository has no automated checks on
  GitHub; tests have been run by hand.
- `make test` passed on a fresh clone with Go 1.22.12 and Go 1.24.4. Tests that
  need a local script are skipped there, and those that need a planner are
  skipped where it is not installed. With both present, nothing was skipped.
- `q28e` and `q28p` accept the generated files. The manual's `track` and `review`
  steps were tried on two made-up durations, not on a real production.
  TaskJuggler 3 is untested.
- The converted *Hamlet* is described in `testdata/README.md`, with the scripts
  that make and check it. For each speaker, its speech and word counts matched a
  separate count of the source's table cells, allowing for continued and shared
  speeches. Speech counts compared locally with Open Source Shakespeare agree for
  many parts and differ for others, partly over shared speeches; the differences
  have not been traced one by one.

### Next

1. Review and merge the pull requests.
2. Role-to-actor mapping: not now. Its input format is undecided.

Trial downloads of the candidates are kept untracked in
`testdata/local/candidates/`.
