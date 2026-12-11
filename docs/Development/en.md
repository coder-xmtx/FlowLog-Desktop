# Development and Construction

## ◈ Requirements

- Go 1.27 or later
- MyGo CLI: the project pins its version as a `tool` dependency in `go.mod`; call it with `go tool mygo`
- Building installers needs platform tools such as NSIS (Windows); see the [MyGo distribution docs](https://mygo.run/docs/distribution)

## ◈ Development

```bash
go tool mygo dev      # Compile, launch, and restart after Go code changes
go test ./...         # Unit tests (entity / repository / service)
go vet ./...          # Static checks
go tool mygo vet .    # MyGo native UI checks (signal reads, element creation, …)
gofmt -l .            # Check formatting
```

## ◈ Project layout

The code follows feature slices; dependencies point one way:

```txt
main → app → workspace → features → shared
```

```text
main.go                    Entry: version, single instance, window, event loop
internal/app/              Assembly: database, dependency injection, window, backup, update
internal/shared/           Shared: clock / components / database / design /
                           feedback / lang (with locales) / platform / utils
internal/features/         Business slices (no imports between them):
                           studylog, journal, todo, documents, settings, wallpaper
internal/workspace/        Composition: title bar, records mode, overview, global overlays
```

Inside a feature:

```txt
entity.go       pure data and local logic
repository.go   the interface a feature needs
service.go      use cases and in-memory signals
sqlite_repo.go  the SQL implementation
schema.go       tables and Migrate
page.go         MyGo native UI
```

See [Architecture.md](../Architecture.md) for details.

## ◈ Build

```bash
go tool mygo build                 # Current platform
go tool mygo build -platform windows/amd64,darwin/arm64
```

Artifacts go to `build/`. Windows produces an installer, macOS a `.app` and `.dmg`, Linux a `.tar.gz`
and an install script.

The version has a single source: `version` in `mygo.json`. `main` embeds it and calls `SetVersion`,
so Settings and the updater read it; the matching `## <version>` section of `CHANGELOG.md` becomes the
release notes.

## ◈ Data

Since 0.7.0 the code and the database are redesigned; 0.6.x databases and backups are not compatible.
Everything lives under an “app root”:

| Run mode                        | App root                                                                 |
| ------------------------------- | ------------------------------------------------------------------------ |
| `go tool mygo dev` / `go run .` | the project directory                                                    |
| Installed app                   | `%APPDATA%\FlowLog` on Windows, `~/Library/Application Support/FlowLog` on macOS, `~/.config/FlowLog` on Linux |
| `FLOWLOG_DATA` set              | that directory (tests, or a synced folder)                               |

Layout under the root:

| Path                | Contents                                          |
| ------------------- | ------------------------------------------------- |
| `data/flowlog.db`   | SQLite database                                   |
| `data/backups/`     | automatic backups (JSON)                          |
| `document/`         | default Markdown vault for the documents mode     |
| `cache/wallpaper/`  | daily image cache, last 7 days only               |
| `window-state.json` | window position and size                          |

On startup, a database from an older version (no application id of ours) or from a newer version is
renamed to `flowlog-legacy-<timestamp>.db` beside it and a fresh one is created: old data is neither
migrated nor deleted.

Each feature's `schema.go` creates its own tables, run in one transaction at startup. Main tables:
`study_entries`, `study_points`, `journal_entries`, `todos`, `doc_vaults`, `doc_links`, `settings`.

**Backups**: Settings can export and restore a JSON backup (`format=1`: settings, study log, journal,
todos, document vaults and links). An automatic backup is written on the first launch of each day to
`data/backups/`, keeping 14 copies by default (configurable); restoring first writes a
“before restore” copy. Old `format=3` backups can no longer be restored.

## ◈ Internationalization

Messages live in `internal/shared/lang/locales/zh-Hans.json` (the source language) and `en.json`;
the code calls generated accessors such as `locales.Xxx()`. After adding or changing messages:

```bash
go tool mygo generate      # regenerate catalog_gen.go
go tool mygo i18n check -generated
```

## ◈ UI testing and automation

MyGo's automation plugin drives a real window: screenshots, element trees, clicks, typing.

```bash
go build -tags e2e -o .scratch/app.exe .
MYGO_AUTOMATION=.scratch/app.sock FLOWLOG_DATA=.scratch/data .scratch/app.exe

mygo-automation open --socket .scratch/app.sock
mygo-automation snapshot -i          # elements with their keys
mygo-automation press key=study-add --settle
mygo-automation fill key=editor-subject "Computer Organization"
mygo-automation screenshot .scratch/shot.png
mygo-automation close
```

`mygo-automation skills` prints the full guide for the installed version. Release builds omit the
`e2e` tag, so the plugin is not shipped.

## ◈ Auto-updates

Updates are signed with an Ed25519 key whose public key is in `mygo.json`; the app checks, downloads,
verifies and replaces files, then restarts.

### Release flow

1. Bump `version` in `mygo.json` and add a `## <version>` section to `CHANGELOG.md`.
2. Commit and tag: `git tag v0.x.x && git push origin v0.x.x`.
3. GitHub Actions uses that CHANGELOG section as the release body, creates a draft release, builds on
   all three platforms and uploads the artifacts.
4. When everything succeeds the release is published; installed apps see it on the next check.

See [.github/workflows/release.yml](../../.github/workflows/release.yml).

### One-time setup

Add to **Settings → Secrets and variables → Actions**:

| Secret                     | Contents                         |
| -------------------------- | -------------------------------- |
| `MYGO_UPDATER_PRIVATE_KEY` | the whole `mygo-update.key` file |

Generate the key with `go tool mygo keygen`; back it up: without it you cannot ship updates to
installed users.

## ◈ Known limits

- Auto-update needs GitHub Releases, or an accessible HTTPS server.
- One window, local single-user data; only one instance may run at a time.
- Document images are local files relative to the document; network images are not loaded.
