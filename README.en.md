<p align="center">
  <img src="resources/icon.png" width="72" alt="FlowLog icon">
</p>

<h1 align="center">FlowLog</h1>

<p align="center">⌈ Turn each day's learning and thinking into one clear flow ⌋</p>

<p align="center">A desktop tool for records and writing: study log, journal, todos, and a Markdown documents mode</p>

<p align="center">
  <a href="README.md">简体中文</a> ·
  <a href="README.en.md">English</a>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/status-Alpha-orange?style=for-the-badge" />
  <img src="https://img.shields.io/badge/API-unstable-red?style=for-the-badge" />
  <img src="https://img.shields.io/badge/breaking%20changes-expected-critical?style=for-the-badge">
</p>

<p align="center">Still in alpha; breaking changes may lose data</p>

---

<p align="center">Built by a student as a small local tool; thanks for your understanding</p>

<p align="center">Developed with DeepSeek Harness and the DeepSeek-V4.1-Flash model</p>

<p align="center">
  <a href="https://awesomemygo.dev/apps/flowlog">
    <img src="https://awesomemygo.dev/badge.svg" alt="Listed on Awesome MyGo">
  </a>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/MyGo-v1.0.0--beta.11-4C5BD4" alt="MyGo v1.0.0-beta.11">
  <img src="https://img.shields.io/badge/Go-1.27-00add8?logo=go" alt="Go 1.27">
  <img src="https://img.shields.io/badge/license-MIT-2f855a" alt="License MIT">
  <img src="https://img.shields.io/badge/platforms-Windows%20%7C%20macOS%20%7C%20Linux-444" alt="Platforms Windows | macOS | Linux">
  <img src="https://img.shields.io/badge/Agent-DeepSeek_Harness-blue?logo=deepseek" alt="Agent DeepSeek Harness">
</p>

<p align="center">
<sub> FlowLog is built with <a href="https://mygo.run">MyGo</a>'s native UI </sub>
<br />
<sub> The interface follows a Material Design 3 style </sub>
</p>

![Records mode](docs/Image/home.en.png)

## ◈ Features

The title bar has three modes: **Records**, **Documents** and **Settings**.

| Area | What it does |
| --- | --- |
| Records · Overview | Daily quote, Bing daily image (downloadable), streak, today's records and todos due in the next two days |
| Records · Study Log | Day cards newest first; an entry has subject, chapter, section, key points and a note; filter by subject, search everything, tick points as reviewed |
| Records · Journal | Plain entries by date; search, edit, delete |
| Records · Todos | All todos; optional due date and priority (high / medium / low); sorted by state, priority and due date; complete, copy, delete with undo, filter |
| Records · Sidebar | A month calendar marks days with records; click one to jump to that day's study log |
| Documents | Markdown writing and reading: default documents live in the app data folder; open local `.md` files, add folders as vaults (file tree), drop a file to open it, link external files to FlowLog; switch between source and reading views; save, save as, new vault |
| Settings | Appearance (dark / light / follow system), language (中文 / English), display name, backup and restore, automatic backups, cache locations (open them directly), shortcuts, about and updates |

## ◈ Documents mode

![Documents mode](docs/Image/docs.zh.png)

- The default vault is `document/` under the app data folder, so a new document is one click away.
- Open local Markdown files and link them to FlowLog for quick access; add any folder as a vault.
- The editor highlights Markdown syntax; the reading view lays text out at a 720 DIP column.

## ◈ Data and privacy

- Everything stays on this machine: database, documents and cache live in the app data folder, and Settings lists each folder and opens it for you.
- Only the last 7 daily images are cached; an old-version database is renamed to `flowlog-legacy-<time>.db` rather than deleted.
- The interface switches between Chinese and English instantly; your content is never translated.

## ◈ Development and build

See [docs](docs/Development/en.md) and [Architecture.md](docs/Architecture.md).

## ◈ License

[MIT](LICENSE) License
