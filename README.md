<p align="center">
  <img src="resources/icon.png" width="72" alt="流记 FlowLog 图标">
</p>

<h1 align="center">流记 · FlowLog</h1>

<p align="center">⌈ 把每天的学习和思考，都记录成一条清晰的流 ⌋</p>

<p align="center">一个记录每日学习情况的桌面应用：按科目、章节与要点组织学记，以及简单记录随笔和待办</p>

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

<p align="center">前期使用 DeepSeek Harness 配合 DeepSeek V4.1 Flash 模型开发</p>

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

流记使用 [MyGo](https://mygo.run) 的原生 UI 模式编写：界面由 Go 代码描述，由 MyGo 在 GPU 上绘制，不加载 WebView 。

UI 界面采用类 Material Design 3 风格：主色、容器层级、圆角与动效都按 MD3 的角色划分。

## ◈ 功能

| 模块   | 说明                                                                                                                         |
| ------ | ---------------------------------------------------------------------------------------------------------------------------- |
| 首页   | 每日寄语（背景为必应每日一图）、连续记录天数、今日要点、待办提醒（今天与明天到期）                                           |
| 学记   | 按日期倒序的记录卡片；一条记录包含科目、章、节、若干要点与备注，可标记要点为已复习；支持按科目筛选与全文搜索，命中的字带高亮 |
| 随笔   | 按日期倒序的一列随笔，记录每天真正想写下的东西；支持搜索、编辑与删除，和学记互不影响                                         |
| 待办   | 全部待办列表；可为每条设置截止日期，按截止日期排序；支持勾选、复制、删除（可撤销）、按状态筛选                               |
| 侧边栏 | 今天记录了多少条、还有多少待办；月历中标出有记录的日子，点一天直接跳到那一天的学记                                           |
| 设置   | 称呼、明暗模式、界面语言（中文 / English）、数据备份与恢复、自动备份、快捷键、关于与版本更新                                 |
| 窗口   | 自绘标题栏：左侧当前时间，右上角最小化 / 最大化 / 关闭；整条可拖动，双击最大化                                               |

## ◈ 开发与构建

详见 [文档](docs/Development/zh-CN.md)

## ◈ 许可

[MIT](LICENSE)
