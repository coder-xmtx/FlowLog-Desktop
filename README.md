<p align="center">
  <img src="resources/icon.png" width="72" alt="流记 FlowLog 图标">
</p>

<h1 align="center">流记 · FlowLog</h1>

<p align="center">⌈ 把每天的学习和思考，都记录成一条清晰的流 ⌋</p>

<p align="center">一个桌面端的记录与写作工具：学记、随笔、待办，以及一个用 Markdown 写文稿的文稿模式</p>

<p align="center">
  <a href="README.md">简体中文</a> ·
  <a href="README.en.md">English</a>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/status-Alpha-orange?style=for-the-badge" />
  <img src="https://img.shields.io/badge/API-unstable-red?style=for-the-badge" />
  <img src="https://img.shields.io/badge/breaking%20changes-expected-critical?style=for-the-badge">
</p>

<p align="center">目前仍处于 alpha 开发状态，可能会进行破坏性更新导致数据丢失</p>

---

<p align="center">开发者只是个大学生，该项目仅作为本地小工具使用，如有不满，还请见谅</p>

<p align="center">前期使用 DeepSeek Harness 配合 DeepSeek-V4.1-Flash 模型开发</p>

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
<sub> 流记使用 <a href="https://mygo.run">MyGo</a> 的原生 UI 编写 </sub>
<br />
<sub> UI 采用类 Material Design 3 风格 </sub>
</p>

![记录模式](docs/Image/home.zh.png)

## ◈ 功能

标题栏上有三个模式：**记录模式**、**文稿模式**、**设置**。

| 模块 | 说明 |
| --- | --- |
| 记录 · 概览 | 每日寄语、必应每日一图（可下载今日图片）、连续记录、今天的记录与近两天的待办提醒 |
| 记录 · 学记 | 按日期倒序的记录卡片；一条记录包含科目、章、节、若干要点与备注，支持按科目筛选与全文搜索，复习要点可勾选 |
| 记录 · 随笔 | 按日期倒序的一列随笔，记录每天真正想写下的东西；支持搜索、编辑与删除 |
| 记录 · 待办 | 全部待办列表；可为每条设置截止日期与重要级（高 / 中 / 低），按状态、重要级与截止日期排序；支持勾选、复制、删除（可撤销）与筛选 |
| 记录 · 侧边栏 | 月历中标出有记录的日子，点一天直接跳到那一天的学记 |
| 文稿 | Markdown 写作与阅读：默认文稿保存在应用数据目录，也可打开本地 `.md` 文件、把文件夹作为仓库（文件树）、拖入文件打开、链接外部文件到流记；右上角切换源码视图与阅读视图，提供保存 / 另存为 / 新建仓库 |
| 设置 | 外观（明暗 / 跟随系统）、界面语言（中文 / English）、称呼、数据备份与恢复、自动备份、缓存位置（可直接打开）、快捷键、关于与版本更新 |

## ◈ 文稿模式

![文稿模式](docs/Image/docs.zh.png)

- 默认仓库在应用数据目录的 `document/` 下，启动即可新建文稿。
- 可以打开本地 Markdown 文件，并“链接到 FlowLog”方便下次快速打开；也可以把任意文件夹添加为仓库。
- 右侧编辑区支持 Markdown 语法高亮，阅读视图按 720 DIP 的正文宽度排版。

## ◈ 数据与隐私

- 全部数据保存在本机：数据库、文稿与缓存都在应用数据目录里，设置页会列出每个目录并能直接打开。
- 每日一图只缓存最近 7 天；旧版本数据库不会被删除，而是改名为 `flowlog-legacy-<时间>.db` 留在原处。
- 界面支持中文与 English 两种语言，切换立即生效；记录内容不会被翻译。

## ◈ 开发与构建

详见 [文档](docs/Development/zh.md) 与 [架构说明](docs/Architecture.md)。

## ◈ 许可

[MIT](LICENSE) License
