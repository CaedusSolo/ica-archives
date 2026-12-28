# ICA Archives

A CLI progress tracker for Hitman World of Assassination using local Peacock data.

## Running

The app currently reads Peacock from `~/peacock`. Run from this repository with
your `localization.json` file in the working directory:

```sh
go run .
go run . --summary
go run . --test
```

The default command polls the player profile every two seconds. `--summary`
prints current challenge totals by applicable mode, known contract completion,
Arcade series progression, and mastery, then exits. `--test` retains the existing
test-profile path under `~/peacock-test`; catalogs still come from `~/peacock`.
The flags can be combined.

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
events. Unknown metadata is shown using IDs; missing localization keeps the
localization key. Failed Elusive attempts, lockouts, and full playthrough history
are not inferred from incomplete challenges.

## Tests

```sh
go test ./...
go test -race -cover ./...
```

Tests create temporary fixtures and do not require or modify a Peacock install.
Use `go run .`, not `go run *.go`: the latter includes test files.
