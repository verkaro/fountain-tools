# Test scripts

| File | Contents |
|---|---|
| `stress.fountain` | Short script covering parser edge cases |
| `signal.fountain` | Short three-scene ensemble script |
| `blocks.fountain` | Pre-scene, solo and silent scenes, several recording blocks |
| `names.fountain` | Names that would collide or lose letters as identifiers |
| `ensemble.fountain`, `ensemble.cast` | Aliases and group roles |
| `golden/` | What `scrip2go` and `script-auditor` write for the scripts above |
| `local/` | Not tracked. Put full-length scripts here that must not be published |

Tests that use `local/Big-Fish.fountain` are skipped when it is absent, so a
fresh clone has no full-length coverage until a redistributable script replaces
it.

Record golden files, here and for a local script (in `local/golden/`), with
`go test ./cmd/... -update`, and review the difference.
