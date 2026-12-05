<p align="center">
  <img src="resources/icon.png" width="72" alt="FlowLog icon">
</p>

<h1 align="center">流记 · FlowLog</h1>

<p align="center">⌈ Turn daily study and thoughts into a clear stream ⌋</p>

<p align="center">A desktop app for recording daily study: organize study notes by subject, chapter, and key points, and keep simple journals and todos</p>

<p align="center">
  <a href="README.md">简体中文</a> ·
  <a href="README.en.md">English</a>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/status-Alpha-orange?style=for-the-badge" />
  <img src="https://img.shields.io/badge/API-unstable-red?style=for-the-badge" />
  <img src="https://img.shields.io/badge/breaking%20changes-expected-critical?style=for-the-badge">
</p>

<p align="center">It's still in alpha development, </p>

<p align="center">so there might be updates that could break things and cause data loss.</p>

---

<p align="center">The developer is just a university student. This project is intended only as a small local tool; please be understanding if it falls short.</p>

<p align="center">Developed with DeepSeek Harness and the DeepSeek V4.1 Flash model</p>

<p align="center">
  <a href="https://awesomemygo.dev/apps/flowlog">
    <img src="https://awesomemygo.dev/badge.svg" alt="Listed on Awesome MyGo">
  </a>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/MyGo-v0.10.0-4C5BD4" alt="MyGo v0.10.0">
  <img src="https://img.shields.io/badge/Go-1.27-00add8" alt="Go 1.27">
  <img src="https://img.shields.io/badge/license-MIT-2f855a" alt="License MIT">
  <img src="https://img.shields.io/badge/platforms-Windows%20%7C%20macOS%20%7C%20Linux-444" alt="Platforms Windows | macOS | Linux">
  <img src="https://img.shields.io/badge/Agent-DeepSeek_Harness-blue?logo=deepseek" alt="Agent DeepSeek Harness">
</p>

FlowLog is built using [MyGo](https://mygo.run)'s native UI mode: the interface is described in Go code and rendered by MyGo on the GPU, without loading a WebView.

The UI follows a Material Design 3-like style: primary colors, container levels, corner radii, and motion are all organized according to MD3 roles.

## ◈ Features

| Module    | Description                                                                                                                                                                                                                                      |
| --------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Home      | Daily quote (with Bing's daily image as the background), consecutive recording days, today's key points, todo reminders (due today and tomorrow)                                                                                                 |
| Study Log | Record cards in reverse chronological order; a record contains subject, chapter, section, several key points, and notes; key points can be marked as reviewed; supports filtering by subject and full-text search, with matched text highlighted |
| Journal   | A column of journal entries in reverse chronological order, recording what you really want to write down each day; supports search, edit, and delete, independent of study notes                                                                 |
| Todos     | All todos; set a due date for each and sort by due date; supports checking, copying, deleting (undoable), and filtering by status                                                                                                                |
| Sidebar   | How many records were made today and how many todos remain; the calendar marks days with records, and clicking a day jumps directly to that day's study notes                                                                                    |
| Settings  | Name, light/dark mode, UI language (Chinese / English), data backup and restore, automatic backup, shortcuts, about, and version updates                                                                                                         |
| Window    | Custom title bar: current time on the left, minimize / maximize / close at the top right; the whole bar is draggable and double-click maximizes                                                                                                  |

## ◈ Development and Construction

View the [document](docs/Development/en.md)

## ◈ License

[MIT](LICENSE)
