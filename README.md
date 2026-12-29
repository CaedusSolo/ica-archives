# ICA Archives

A CLI progress tracker for Hitman World of Assassination using local Peacock data.

## Running

The app currently reads Peacock from `~/peacock`. Run from this repository with
your `localization.json` file in the working directory:

```sh
go run .
go run . --summary
go run . --summary --destination "Sapienza"
go run . --outstanding
go run . --outstanding --destination "Sapienza"
go run . --test
```

The default command polls the player profile every two seconds. `--summary`
prints current challenge totals by applicable mode and category, known contract completion,
Arcade series progression, and mastery, then exits. `--test` retains the existing
test-profile path under `~/peacock-test`; catalogs still come from `~/peacock`.
`--test` can be combined with either report command. `--summary` and
`--outstanding` are mutually exclusive.

Category statistics show completed, outstanding, total, and completion percentage
for each category within each destination. They use the full catalog, including
completed challenges and challenges absent from the profile. Global challenges
have their own section. Each challenge ID is counted once, even when it applies
to several modes. `--summary --destination` filters every summary section to the
selected destination and includes Arcade series with a level at that destination.

`--outstanding` lists incomplete catalog challenges by destination and mission,
including challenges absent from the player profile. Each destination shows
completed/total counts, a completion percentage, and the outstanding count.
Within each destination, missions and their challenges are sorted by name.
Destination-wide challenges follow the named missions, and each challenge shows
its category. Challenges tied to a map variant are grouped with that variant's
primary mission (for example, movie-set challenges under The Icon). Parent-location
challenges remain destination-wide. This grouping does not restrict which other
game modes can complete a challenge. Challenges associated with multiple missions appear once in a
group listing those missions. Global challenges appear once in their own section and are excluded when a
destination is selected. Shared challenges are counted once per report.

`--destination` requires `--summary` or `--outstanding` and accepts a case-insensitive short
name, full displayed name (such as `Sapienza, Italy`), or parent location ID.
Unknown or ambiguous names produce an error. Both report commands read the
profile once and exit; the default command continues to monitor completions.

Localization combines the hashed `localization.json` export with Peacock's
English overrides in `~/peacock/resources/locale.json`. The overrides supply
Peacock-specific challenge and mission names. If a key is missing from both
sources, output preserves the raw name, description, or mission-title key.
Unavailable labels are used only when the source text is empty. Updating the
base export supplies missing game text.

## Supported progress

- Story missions, Elusive Targets, Contracts, Sniper Assassin, and Arcade challenges.
  Escalation and Special Assignment contracts are also classified from metadata.
- Local and Featured contract completion from `PeacockPlayedContracts`.
- Arcade current levels and completed series from `PeacockEscalations` and
  `PeacockCompletedEscalations`. Reaching the last level does not mark it complete.
- Destination mastery and individual Sniper rifle mastery. Sniper level changes
  are reported even when no new challenge completes.

Challenge and mastery packages must explicitly include `h3` in `GameVersions`.
Shared packages supporting several games are included. Contract manifests are
discovered recursively; creation templates are not treated as playable modes.
Saved custom contracts in `peacock/contracts/` are read as JSON (`.json` or `.ocre`).
Newly encountered contract history triggers a refresh of that local catalog.

Shared challenges have one completion record and can appear in multiple mode
totals. These totals must not be added together. Event counts are scoped to a
mode and destination, a global milestone category, or Arcade challenges. A
batch of newly completed challenges increments from the previous profile, in
stable ID order; the profile does not record their actual completion order.

The displayed mode describes challenge applicability. Shared challenge
completions do not identify the mission or mode actually played. Sniper challenge
notifications use the Completed/Description/Mission/Location/Category/Mastery/
Progress layout. Mastery uses the single changed rifle track, or the
mission's declared single-player rifle when no track changed. Ambiguous changes
retain labelled tracks. The summary lists every rifle track.

Sniper level changes without a newly completed challenge use an aligned
Updated/Mission/Location/Mastery/Progress block. When a challenge notification
already shows the mastery change, no duplicate mastery update is printed.

Contract totals cover the known local and bundled Featured catalog, not all
published contracts. Played entries are not counted as completed without their
`Completed` flag. Replays of already-completed contracts are not new completion
events. Unknown metadata is shown using IDs; untranslated keys remain visible
in output. Failed Elusive attempts, lockouts, and full playthrough history
are not inferred from incomplete challenges.

## Tests

```sh
go test ./...
go test -race -cover ./...
```

Tests create temporary fixtures and do not require or modify a Peacock install.
Use `go run .`, not `go run *.go`: the latter includes test files.
