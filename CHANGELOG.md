# Changelog

All notable changes to bojack. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow
[Semantic Versioning](https://semver.org/).

## [Unreleased]

## [0.2.0] - 2026-12-17

### Added

- The main menu shows the version and path of the `runway` CLI in use, and
  says when it is missing or not logged in. `r` checks again.
- Errors from a CLI that is not logged in, or not installed, say how to fix
  it.
- Search within an app's logs: `/` on the Logs tab narrows the fetched lines
  to those containing the text you type.

### Changed

- Stats charts span the whole selected interval, so a metric with data for
  only part of it shows the gap instead of being stretched across the chart.
- The Stats header shows the spacing of the data points, such as
  `1h per point`.
- Updated the terminal UI libraries: Bubble Tea 2.4, Lip Gloss 2.1, Bubbles
  2.2.2 and ntcharts 2.11.

## [0.1.2] - 2026-11-09

### Fixed

- Resizing the terminal no longer starts a busy loop, and every open view now
  adapts to the new size.
- Pressing `↓` or `p` on a Stats tab before its data arrived could crash the app
  once it did.
- Table cells with wide characters (CJK, emoji) no longer crash the app.
- A slow reply for an app, service or volume you've already left no longer
  shows up in the next one you open.
- Secret masking: quoted DSN passwords (`password='a b'`) are fully hidden;
  `Bearer`/`Basic` credentials and PEM keys are masked under any config key;
  `AUTHORIZATION` and `COOKIE` keys count as secret; DSN fields named like
  secrets are masked.
- If setting a config value fails and the CLI echoes it back, the value is
  hidden in the error.

## [0.1.1] - 2026-11-08

### Changed

- The main menu and the terminal title say "Bojack - Runway Manager".
- An empty Backups tab explains that dev plans have no backups.

## [0.1.0] - 2026-11-08

First release. Checked against runway CLI 1.49.0.

### Added

- Apps: list with type, plan, region, role and status; detail tabs for Info,
  Processes, Stats, Config, Domains, Sharing and Logs.
- Services: details, stats (including database metrics), config, backups and DSN.
- Stats for apps and services: an overview line per metric (latest value
  against the plan limit, plus a usage gauge with the interval's peak marked)
  and a line chart of the selected
  metric with time and value axes and the warning/critical thresholds. Intervals
  from 1h to 30d. Pin a metric (`p`) to chart it above another, over the same
  time range, to compare them.
- Logs: filter by app, build and system logs, time range and line limit.
- Follow mode (`f`) auto-refreshes stats and logs every 15 seconds.
- Lists for volumes, domains, policies, regions, plans, templates, registries,
  SSH keys and API keys, with a `/` filter. Template and volume detail views.
- Secrets in config and DSNs are masked until you press `v`.
- Actions, each behind a confirmation: restart an app or service, create a
  service backup, re-check domain verification, set or remove app and service
  config keys, move an app to another plan and grow a volume.
- Click a tab to switch to it.
- `--version` flag.
- Release binaries for Linux, macOS and Windows.

[Unreleased]: https://github.com/henrrrik/bojack/compare/v0.2.0...HEAD
[0.2.0]: https://github.com/henrrrik/bojack/compare/v0.1.2...v0.2.0
[0.1.2]: https://github.com/henrrrik/bojack/compare/v0.1.1...v0.1.2
[0.1.1]: https://github.com/henrrrik/bojack/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/henrrrik/bojack/releases/tag/v0.1.0
