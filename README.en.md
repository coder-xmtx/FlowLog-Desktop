> [!warning]
> This repository is currently archived and maintenance is paused for now.
>
> The first development was so bad, and I don't have much time or energy left.
>
> AI has almost dampened my interest in development.

<p align="center">
  <img src="resources/icon.png" width="72" alt="FlowLog icon">
</p>

<h1 align="center">FlowLog · 流记</h1>

<p align="center">⌈ Record each day's learning and reflections as a clear stream ⌋</p>

<p align="center">A desktop app for recording daily study: organize study notes by subject, chapter, and key points, and keep simple jottings and to-dos</p>

<p align="center">
  <a href="README.md">简体中文</a> ·
  English
</p>

<p align="center">
  <img src="https://img.shields.io/badge/status-Alpha-orange?style=for-the-badge" />
  <img src="https://img.shields.io/badge/API-unstable-red?style=for-the-badge" />
  <img src="https://img.shields.io/badge/breaking%20changes-expected-critical?style=for-the-badge">
</p>

<p align="center">The project is still in alpha development and may introduce breaking changes that cause data loss</p>

---

<p align="center">The developer is just a university student. This project is intended only as a local utility; please be understanding if it doesn't meet your expectations</p>

<p align="center">Early development used DeepSeek Harness with the DeepSeek V4.1 Flash model</p>

<p align="center">
  <a href="https://awesomemygo.dev/apps/flowlog">
    <img src="https://awesomemygo.dev/badge.svg" alt="Listed on Awesome MyGo">
  </a>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/MyGo-v1.0.0--beta.6-4C5BD4" alt="MyGo v0.10.0">
  <img src="https://img.shields.io/badge/Go-1.27-00add8?logo=go" alt="Go 1.27.3">
  <img src="https://img.shields.io/badge/license-MIT-2f855a" alt="License MIT">
  <img src="https://img.shields.io/badge/platforms-Windows%20%7C%20macOS%20%7C%20Linux-444" alt="Platforms Windows | macOS | Linux">
  <img src="https://img.shields.io/badge/Agent-DeepSeek_Harness-blue?logo=deepseek" alt="Agent DeepSeek Harness">
</p>

<p align="center">
<sub> FlowLog is built with <a href="https://mygo.run">MyGo</a>'s native UI </sub>
<br />
<sub> The UI follows a Material Design 3-like style </sub>
</p>

![home](docs/Image/home.en.png)

## ◈ Features

| Module   | Description                                                                                                                                                                        |
| -------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Home     | Daily quote, daily image, recording streak, today's key points, and to-do reminders (due today and tomorrow)                                                                       |
| StudyLog | Record cards in reverse chronological order; each record contains a subject, chapter, section, several key points, and remarks; supports filtering by subject and full-text search |
| Journal  | A reverse-chronological list of jottings—the things you really want to write down each day; supports search, editing, and deletion, independent of study notes                     |
| To-dos   | A list of all to-dos; set a due date for each and sort by due date; supports checking, copying, and deleting (undoable), and filtering by status                                   |
| Sidebar  | The monthly calendar marks days with records; click a day to jump directly to that day's study notes                                                                               |
| Settings | Display name, light/dark mode, UI language (Chinese / English), data backup and restore, automatic backup, keyboard shortcuts, about, and version updates                          |

## ◈ Development and Build

See [docs](docs/Development/en.md)

## ◈ License

[MIT](LICENSE) License
