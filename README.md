# ICA Archives

A desktop and CLI progress tracker for Hitman World of Assassination using local Peacock data.

## Desktop app

The first desktop interface uses Wails v2 with a plain HTML/CSS/JavaScript frontend.
It includes a destination overview with mastery and completion totals, a searchable
challenge browser with a detail panel, and completion history. Challenge filters can
be combined with outstanding/completed/all status; global challenges have their own
selection. The same Go catalog, applicability rules, and history store power both interfaces.

Desktop destinations and destination selectors follow Peacock's campaign order,
from Paris through Carpathian Mountains, followed by Himmelstein, Hantu Port, and
Siberia. ICA Facility and Secret Location follow those destinations; unknown
locations and global challenges appear last.

Opening a destination shows its hero, live mastery and challenge totals, and four
tabs. **Overview** displays a localized location description when the catalog
provides one, otherwise the primary mission's in-game briefing, labelled as such.
The primary mission prefers main missions over seasonal flashbacks, then follows
Peacock's sublocation order, with contract ID breaking ties. **Challenges** retains search, mission grouping, and collapsible filters;
selecting a challenge opens its details in a dialog. Resetting filters stays within
the destination. **Mastery** shows the destination level and recorded XP, or each
Sniper rifle's separate track. **Unlocks** is intentionally blank for now.
All trilogy campaign destinations, the three Sniper Assassin locations, and ICA Facility
use the supplied artwork in `frontend/assets`. Other
destinations use the green title panel until artwork is supplied. Runtime assets are explicitly embedded in
`main_desktop.go`, so design-reference screenshots are not packaged.

The interface adapts the supplied Tailwind Plus **Transmit** design: a pale fixed
sidebar, vertical identity strip, pastel waveform, spacious content rows, and a
bottom profile-status bar. Satoshi fonts and the decorative SVG are bundled locally,
so rendering does not require an internet connection. The design is implemented in
plain CSS and JavaScript; no Next.js server or Tailwind build step is needed.
See [design attribution](docs/design.md) for the source and license information.

Run the desktop development app from the repository root:

```sh
./ica-archives
```

To use the same test profile as the CLI:

```sh
./ica-archives --test
```

The launcher starts Wails development mode with automatic rebuilding; press Ctrl+C
to stop it. It uses the pinned Wails version, so no separate Wails CLI installation
is required. Go and the platform's native development tools are still required.
Run `./ica-archives --help` for usage. You can also launch it by its full path from
another working directory.

The underlying commands remain available:

```sh
go run github.com/wailsapp/wails/v2/cmd/wails@v2.17.0 dev
go run github.com/wailsapp/wails/v2/cmd/wails@v2.17.0 dev -appargs "--test"
```

With the Wails CLI installed, the test-mode equivalent is `wails dev -appargs "--test"`.
For an already-built app, start its executable directly:

```sh
"./build/bin/ICA Archives.app/Contents/MacOS/ICA Archives" --test
```

Test mode reads `~/peacock-test/userdata/users/c291cd1f-35a2-4d6e-8ab3-4ce4852724a3.json`,
while catalog data still comes from `~/peacock`. Its history uses the separate
`peacock-test` directory. The window title and connection status identify test mode.

Build a packaged app:

```sh
go run github.com/wailsapp/wails/v2/cmd/wails@v2.17.0 build
```

On macOS the result is `build/bin/ICA Archives.app`. The Wails build requires the
platform's native development tools; see [Wails installation](https://v2.wails.io/docs/gettingstarted/installation/).
There is no frontend package-install or bundling step. The `gui` build tag selects
the desktop entry point; ordinary `go run .` and `go test ./...` retain the CLI and
do not require compiling the native window code.

The desktop currently uses `~/peacock` and the same first-profile selection as the
CLI. It looks for the localization export at its remembered location, in
`ica-archives/localization.json` under the user configuration directory, in the
working directory, or next to the executable. If missing, use **Choose localization
export…** to select the existing file. The app validates it and remembers the path
in `ica-archives/desktop-settings.json` under the user configuration directory.
It does not copy or bundle your localization export or Peacock data.

While the window is open, the frontend refreshes the profile every two seconds and
records newly observed completions. Failed reads keep the last successful view, with
an error message; failed history writes are retried. Startup does not backfill earlier
completions. Only one desktop instance per profile mode is allowed. Avoid running the CLI monitor for
the same player at the same time, since the history store has a single writer.

The desktop backend tests use temporary fixtures and cover startup, filtering,
completion detection, malformed profile reads, history retries, localization selection,
and concurrent UI requests. Native builds have been checked on macOS arm64.

## Running the CLI

The app currently reads Peacock from `~/peacock`. Run from this repository with
your `localization.json` file in the working directory:

```sh
go run .
go run . --summary
go run . --summary --destination "Sapienza"
go run . --outstanding
go run . --outstanding --destination "Sapienza"
go run . --outstanding --destination "Sapienza" --mission "World of Tomorrow"
go run . --outstanding --destination "Paris" --search "poison"
go run . --outstanding --category assassination --mode Story
go run . --history
go run . --history --destination "Paris"
go run . --test
```

The default command polls the player profile every two seconds. `--summary`
prints current challenge totals by applicable mode and category, known contract completion,
Arcade series progression, and mastery, then exits. `--test` retains the existing
test-profile path under `~/peacock-test`; catalogs still come from `~/peacock`.
`--test` can be combined with any report command. `--summary`, `--outstanding`,
and `--history` are mutually exclusive.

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

`--destination` requires `--summary`, `--outstanding`, or `--history` and accepts a case-insensitive short
name, full displayed name (such as `Sapienza, Italy`), or parent location ID.
Unknown or ambiguous names produce an error. Summary and outstanding reports read the
profile once and exit; history reads the saved completion records and exits.
The default command continues to monitor completions.

## Challenge search and filters

`--outstanding` supports four additional filters, which can be combined with
each other and `--destination`. A challenge must match every supplied filter.

- `--search`: a case-insensitive substring of the displayed challenge name or
  description. Untranslated keys remain searchable when localization is missing.
- `--mission`: an exact mission title or contract ID, case-insensitive. A destination
  can disambiguate repeated titles; otherwise an ambiguity error lists matching IDs.
  Mission matching uses applicability, including shared destination challenges and
  known levels of a selected series. Existing mission grouping is preserved.
- `--category`: an exact category, case-insensitive, such as `assassination`, `feats`,
  or `classic`. `Uncategorized` selects challenges with no category.
- `--mode`: an applicable mode, case-insensitive: `Story`, `Elusive Target`,
  `Contracts`, `Sniper Assassin`, `Arcade`, `Escalation`, or `Special Assignment`.
  `Unknown` selects challenges without an identified mode. Quote names with spaces.

These flags require `--outstanding`; they do not change monitoring, summary, or
history output. Unknown categories and modes produce errors listing available values.
A mission outside the selected destination is rejected. Valid filters with no matches
produce an explicit empty result.

Filtered reports label their filters and calculate completed, outstanding, and total
counts from matching challenges only. Completed matches contribute to the totals but
are not listed as outstanding. Shared challenges still count once. A mode filter
describes where a challenge can be completed, not the mode actually played.

As with unfiltered reports, selecting a destination excludes global challenges.
A mission filter without a destination can include applicable global challenges in
their own group. The underlying query returns structured challenge definitions
independently of completion status and terminal output, for reuse by the desktop app.

## Challenge completion history

The monitor saves the first observed completion of each challenge, separately for
each player. `--history` displays these records newest first, with optional
destination filtering. Names and descriptions are resolved using the current
catalog and localization. Unknown challenge IDs remain visible in the unfiltered
view. Mission and mode labels describe applicability, not what was actually played.

Records contain a challenge ID and a UTC `observedAt` timestamp. This is when a
successful poll noticed the change, not the game's exact completion time. Events
from one poll share a timestamp and are ordered by ID. Challenges already complete
at startup, including completions while the app was closed, are not backfilled.
Repeated polls, restarts, and resetting then recompleting a challenge do not create
duplicate history records or replace the first observation time. Live notifications
still report newly observed incomplete-to-complete transitions.

History is stored as versioned JSON under the operating system's user configuration
directory. On macOS, the normal profile path is:

```text
~/Library/Application Support/ica-archives/history/peacock/<player-id>.json
```

Test profiles use the separate `peacock-test` subdirectory. The monitor prints the
exact history path at startup. Peacock files are never modified, and read-only
report commands do not create history files.

Each save replaces the history file atomically. Failed saves are logged, and pending
records stay in memory for retry on the next successful profile poll. If the process
exits before a successful retry, those unsaved records are lost. Invalid or unsupported
history files produce an error and are left untouched. Use one monitoring process
per player history file; concurrent writers are not supported by this initial store.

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
notifications use the Completed/Description/Mission/Mode/Location/Category/Mastery/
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
