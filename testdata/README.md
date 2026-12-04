# Test scripts

| File | Contents |
|---|---|
| `stress.fountain` | Short script covering parser edge cases |
| `signal.fountain` | Short three-scene ensemble script |
| `blocks.fountain` | Pre-scene, solo and silent scenes, several recording blocks |
| `names.fountain` | Names that would collide or lose letters as identifiers |
| `ensemble.fountain`, `ensemble.cast` | Aliases and group roles |
| `hamlet.fountain` | *Hamlet*, the full-length script. See below |
| `hamlet-convert/` | The scripts that made and check `hamlet.fountain` |
| `golden/` | What `scrip2go` and `script-auditor` write for the scripts above |
| `local/` | Not tracked. Put full-length scripts here that must not be published |

Tests that use `local/Big-Fish.fountain` or `local/Barrier15-ep01.fountain` are
skipped when it is absent.

Record golden files, here and for a local script (in `local/golden/`), with
`go test ./cmd/... -update`, and review the difference.

## Hamlet

`hamlet.fountain` is not covered by this repository's MIT license. It was
converted from the
[Standard Ebooks edition](https://standardebooks.org/ebooks/william-shakespeare/hamlet),
from [its source](https://github.com/standardebooks/william-shakespeare_hamlet)
at commit `55d4c40320819408a035793fd5eccfab0d7688d0`. That repository says:

> The source text and artwork in this ebook are believed to be in the United
> States public domain; that is, they are believed to be free of copyright
> restrictions in the United States. They may still be copyrighted in other
> countries, so users located outside of the United States must check their local
> laws before using this ebook. The creators of, and contributors to, this ebook
> dedicate their contributions to the worldwide public domain via the terms in the
> [CC0 1.0 Universal Public Domain Dedication](https://creativecommons.org/publicdomain/zero/1.0/).

How the conversion writes it:

- Each scene has a forced heading made of its act, number and setting. Acts are
  also sections.
- Speakers keep the names the edition gives them, in upper case, such as `KING`.
- A speech shared by two characters is dual dialogue, with the whole speech under
  each name, so both are in the scene and its words count twice.
- A speech that goes on after a stage direction on its own line starts again with
  `(CONT'D)`, so it counts as two speeches.
- Stage directions within a speech are parentheticals; others are action.
  Endnote references are left out.

The expected values in the tests are what these tools read from the file.

To make the file again, from the top of this repository (the converter will not
replace an existing file):

```bash
git clone https://github.com/standardebooks/william-shakespeare_hamlet /tmp/se-hamlet
git -C /tmp/se-hamlet checkout 55d4c40320819408a035793fd5eccfab0d7688d0
python3 -I testdata/hamlet-convert/convert.py /tmp/se-hamlet/src/epub/text \
    55d4c40320819408a035793fd5eccfab0d7688d0 /tmp/hamlet.fountain
cmp /tmp/hamlet.fountain testdata/hamlet.fountain
```

`check.py` compares each speaker's speeches and words with the source, without
using the converter's code:

```bash
go run ./cmd/script-auditor -o /tmp/hamlet-roles.csv testdata/hamlet.fountain
python3 -I testdata/hamlet-convert/check.py /tmp/se-hamlet/src/epub/text /tmp/hamlet-roles.csv
```
