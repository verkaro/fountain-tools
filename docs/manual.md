# User manual

Two commands for planning an audio drama from a
[Fountain](https://fountain.io) script:

- `scrip2go` estimates the recording sessions and writes them as a `.tjp`
  project file.
- `script-auditor` writes casting reports as CSV: who speaks, how much, in which
  scenes, and which parts one actor could double.

The examples use the *Hamlet* in `testdata/`, and are run from the top of the
repository.

- [Build](#build)
- [First run](#first-run)
- [How your script is read](#how-your-script-is-read)
- [Casting reports](#casting-reports)
- [Recording schedule](#recording-schedule)
- [Cast file](#cast-file)

## Build

Go 1.22 or later is needed. There are no other dependencies.

```bash
make build   # writes ./scrip2go and ./script-auditor
```

## First run

Start by checking what was read from your script:

```bash
./script-auditor testdata/hamlet.fountain
```

```text
Character,Words,Speeches,Share %,Scenes
HAMLET,11534,366,39.03,13
KING,4078,108,13.80,11
POLONIUS,2648,88,8.96,8
```

Look down the whole list for names that are not characters, and for one character
under two spellings. Fix the script, or join names with a
[cast file](#cast-file), before relying on any figure.

Flags go before the script name, in both commands.

## How your script is read

**Only speaking characters count as being in a scene.** Someone who is present
but silent is not counted. A voice-over, `(V.O.)`, is speech and counts.

| In the script | How it is read |
|---|---|
| Title page | Skipped |
| Scene heading | A line with a blank line before it, starting `INT`, `EXT`, `EST`, `I/E`, `INT/EXT` or `EXT/INT`, then `.`, a space or `/`, in upper or lower case. Or `.` followed by a letter or digit, to force one |
| Scene numbers | Scenes are numbered in order. A `#12#` on the heading is listed as the script number |
| Speech before the first heading | Kept, as scene 0 |
| Character cue | A line in upper case, with a blank line before it and text on the next line, no longer than 50 bytes. Extensions such as `(O.S.)` or `(on phone)` are not part of the name |
| `@McCLANE` | Forces a cue, for a name that is not all upper case |
| Dialogue | Everything up to the next blank line. A line of exactly two spaces keeps the speech going |
| Dual dialogue, `^` | Both characters speak |
| Parentheticals | On their own lines, they are not counted as spoken words |
| Notes `[[ ]]`, boneyard `/* */` | Ignored |
| Lines starting `#` or `=` | Ignored: sections, synopses and page breaks |

Some upper-case lines are never cues: common transitions and shot headings, lines
such as `THE END` or `LATER`, lines ending in `:`, lines naming two people with
`AND` or `&`, and lines starting `!` or `>`.

Watch for these:

- An upper-case line such as `THE DOOR SLAMS.`, with a blank line before it and
  text straight after, is read as a cue. Start it with `!` to mark it as action.
- An aside inside a spoken line, as in `(aside) Hi.`, is counted as spoken. Put
  it on its own line.
- A shared cue such as `ANNA / BEN` is read as one name. Write two speeches, the
  second marked `^`.
- A scene heading with no blank line before it is not seen, and its scene joins
  the one before.

## Casting reports

```bash
./script-auditor testdata/hamlet.fountain                      # roles
./script-auditor -report scenes testdata/hamlet.fountain
./script-auditor -report candidates -o doubling.csv testdata/hamlet.fountain
```

| Flag | Default | Meaning |
|---|---|---|
| `-report` | `roles` | `roles`, `scenes`, `doubling` or `candidates` |
| `-o` | standard output | Output file. An existing file is never replaced |
| `-cast` | none | [Cast file](#cast-file) |

Use `-` as the script name to read from standard input.

### roles

One row for each character, most words first: spoken words, speeches (blocks of
dialogue under a cue), share of all dialogue as a percentage, and the number of
scenes in which they speak. The sample is under [First run](#first-run).

### scenes

One row for each scene, including silent ones. Names are separated by semicolons.

```text
Scene,Script number,Header,Speakers,Cast size,Words,Group roles
1,,"ACT I, SCENE I. Elsinore. A platform before the castle.",BERNARDO; FRANCISCO; HORATIO; MARCELLUS,4,1319,
```

### doubling

One row for each pair of characters: how many scenes they share, and `yes` where
they share none.

```text
Character A,Character B,Shared scenes,Can double
ALL,BERNARDO,1,no
ALL,CAPTAIN,0,yes
```

### candidates

Only the pairs that never share a scene, with the size of each part.

```text
Character A,Words A,Scenes A,Character B,Words B,Scenes B
ALL,11,4,CAPTAIN,84,1
```

Doubling looks only at shared scenes. Whether two voices would sound too alike,
or an actor can change between neighbouring scenes, is for you to judge.

## Recording schedule

```bash
./scrip2go -inspect testdata/hamlet.fountain          # review, write nothing
./scrip2go -o hamlet.tjp testdata/hamlet.fountain     # write the schedule
```

Neither command replaces an existing file, so a `.tjp` you have edited is safe. To
run again, give another name with `-o`, or remove the old file.

| Flag | Default | Meaning |
|---|---|---|
| `-o` | `<script name>.tjp`, in the current directory | Output file. An existing file is never replaced |
| `-start-date` | `2026-01-01` | Project start, as `YYYY-MM-DD`. It is not checked |
| `-principal-scenes` | `5` | Scenes needed to count as a principal |
| `-words-per-hour` | `150` | Spoken words per studio hour. Give a number above zero |
| `-min-effort` | `0.25` | Least hours for a scene |
| `-split-overdubs` | off | Separate tasks for principals and the rest |
| `-cast` | none | [Cast file](#cast-file) |
| `-inspect` | off | Print the analysis and write nothing |
| `-v` | off | Also print weights and block assignments to standard error |

### How scenes are scheduled

- A **principal** speaks in at least `-principal-scenes` scenes.
- Scenes with the same set of principals form a **block**, to be recorded
  together. Blocks are ordered by their first scene, and each task depends on the
  one before.
- A scene with no principal is a **solo scene**. It depends on the nearest earlier
  scene that has one.
- A scene's effort is its spoken words divided by `-words-per-hour`, but at least
  `-min-effort`, rounded to a tenth of an hour. The default minimum therefore
  shows as `0.3h`.
- A scene in which nobody speaks gets no task.

### Reading the inspection

`-inspect` lists the principals and the others, then the blocks, the scenes that
mix principals with others (overdub candidates), the solo scenes and the totals.
For *Hamlet* it ends:

```text
TOTALS
  Blocks: 17   Solo scenes: 0   Total tasks: 20
  Estimated recording hours: 197.1h  (not counting breaks, setup, direction)
```

These totals never include the extra overdub tasks of `-split-overdubs`.

### The project file

Each scene is a task:

```text
task block_hamlet_horatio_s004 "Sc.4 ACT I, SCENE IV. The platform." {
    effort 4.7h
    allocate hamlet  # also requires: horatio, marcellus
    depends block_laertes_ophelia_polonius_s003
    # supporting: MARCELLUS
}
```

A task allocates **one** actor, the one with the most scenes. The others needed
in the room are only named in the `# also requires:` comment, so the planner's
load figures and clash checks leave them out. Check their availability yourself.

The comment at the end of the file summarizes every actor's load. An actor's
hours are the whole effort of each scene they speak in, however small their part
in it.

With `-split-overdubs`, a scene with both principals and others becomes two
tasks. The principals' task keeps the scene's effort. The overdub task adds 60%
of it (not less than the minimum), so the total goes up. At the default minimum
of 0.25 hours, an overdub task is written as `0.2h`. Later scenes wait only for
the principals. The task count printed when the command finishes does not
include the overdub tasks; the comment at the top of the file does.

### Choosing words per hour

Rules of thumb to start from, not measurements:

| Production | Words per studio hour |
|---|---|
| Single-voice narration | 250–300 |
| Experienced cast, light direction | 180–220 |
| Typical audio drama, two or three actors | 120–160 |
| Heavy direction or emotional material | 80–100 |
| Large ensemble, many takes | 60–80 |

### Planning from the file

The result is an estimate for a producer to edit, not an optimized schedule. The
files are written for the `q28e` and `q28p` planners, which are not part of this
repository and read a subset of TaskJuggler syntax. TaskJuggler 3 has not been
tried.

1. Review the script with `-inspect`.
2. Write the file, setting `-start-date`.
3. Adjust the `effort` of scenes you know to be harder or easier.
4. Plan it: `q28e plan hamlet.tjp`.
5. Where actors are only free from a certain day, add a line such as
   `start 2026-03-02` inside the task.
6. To recalibrate, run `q28e track hamlet.tjp sessions`, which writes a file for
   each task in `sessions/`. When a session is done, fill in its
   `actual_duration` (such as `"40m"`) and set `status` to `"Done"`. Then run
   `q28e review sessions`.

## Cast file

A script can't say that two names are one part, or that a name is a crowd. Both
commands read this from a file given with `-cast`, one decision on each line:

```text
# The same part at two ages.
YOUNG EDWARD = EDWARD
group: THE CROWD
```

- `ALIAS = NAME` counts the alias as that character everywhere.
- `group: NAME` marks a group role.
- Write names exactly as the `roles` report prints them.
- `#` starts a comment only at the start of a line, since `GUARD #2` is a name.
- A group that is also renamed is named by its new name.
- An alias of itself, two targets for one alias, a chain of aliases, or a group
  line naming an alias stops the command with an error.
- A name that looks mistyped gives a warning.

A group role is not cast. It has no row in `roles`, is in no doubling pair and
does not help to form blocks. Its words still count towards scene length and
studio time, and towards the total behind each share, so shares then add up to
less than 100. Where nobody but a group speaks, the schedule books the group.

For *Hamlet*, a file with these lines treats the crowd cues as groups:

```text
group: ALL
group: DANES
```
