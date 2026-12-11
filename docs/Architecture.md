# 架构说明

## 目标

0.7.0 起，FlowLog 按 **feature-slice（垂直切片）** 组织代码：每个功能自己管住
自己的实体、数据库、业务逻辑与页面；外壳只负责组装；应用层只负责依赖注入。
依赖方向严格单向，读代码时能从一个功能一路看到底，不必在几个大文件之间跳来跳去。

## 依赖方向

```txt
main → app → workspace → features → shared
```

- **features 之间不允许互相 import。** 需要共享的东西放进 `shared/`；需要把多个
  feature 合在一起展示的页面（概览、侧边栏）放进 `workspace/`。
- **features 不 import app、workspace。** 页面只依赖自己 feature 的 service 与
  `shared/*`；跨功能能力（备份、更新、缓存位置、窗口动作）由 app 通过接口注入。
- **shared 不认识业务。** 它只提供颜色、组件、路径、i18n、时钟、数据库连接这类
  通用能力。
- **app 不画界面。** 它打开数据库、构造各 feature 的 service、开窗口，并把应用级
  能力注入给界面。

## 目录结构

```txt
main.go                      入口：读版本号、单实例锁、开窗口、跑事件循环
internal/
├── app/                     组装层：数据库、依赖注入、窗口、备份、更新
│   ├── app.go               App 状态、New/Start、Env（设置页需要的能力）
│   ├── backup.go            JSON 备份的导出、恢复与每日自动备份
│   └── update.go            自动更新
├── shared/                  共享层
│   ├── clock/               今天 / 现在两个信号，跨零点自动更新
│   ├── components/          通用组件（按钮、卡片、对话框、字段、导航项、月历…）
│   │   └── icon/            全部 SVG 图标
│   ├── database/            SQLite 打开、旧库隔离、Migrator 契约
│   ├── design/              MD3 色板、主题、字号、圆角、尺寸
│   ├── feedback/            全局提示与确认框中心
│   ├── lang/                界面语言辅助 + locales 目录（catalog_gen.go 由 MyGo 生成）
│   ├── platform/            路径、系统文件管理器、文件对话框、版本信息
│   └── utils/               日期、ID、文本、格式化
├── features/                业务层（垂直切片，互不 import）
│   ├── studylog/            学记
│   ├── journal/             随笔
│   ├── todo/                待办
│   ├── documents/           文稿模式（Markdown 阅读与写作）
│   ├── settings/            设置
│   └── wallpaper/           必应每日一图（无页面，供概览与设置使用）
└── workspace/               组装层：把 feature 页面装进窗口外壳
    ├── deps.go              外壳依赖与模式定义
    ├── shell.go             根视图：主题、语言、快捷键、弹层、标题栏
    ├── titlebar.go          应用标识 + 三个模式 + 窗口按钮
    ├── records.go           记录模式：侧边栏 + 页面路由
    └── overview.go          记录模式的概览页（问候、每日一图、统计、提醒）
```

## 一个 feature 的内部结构

```txt
internal/features/<feature>/
├── entity.go        纯数据与本地逻辑（不 import 数据库 / UI / locales）
├── repository.go    接口契约：这个功能需要哪些读写操作
├── service.go       业务用例：内存状态（信号）、校验、落库、提示
├── sqlite_repo.go   接口的 SQLite 实现（只有这里写 SQL）
├── schema.go        表结构 + Migrate(tx)，实现 database.Migrator
└── page.go          MyGo 原生 UI：只负责渲染与调用 service
```

依赖关系（箭头指向被依赖的一方）：

```txt
page.go → service.go → repository.go ← sqlite_repo.go
                              ↑
                          schema.go（建表）
```

- `page.go` 不写 SQL、不碰文件系统。
- `service.go` 不画界面：用户可见的提示与确认框交给 `shared/feedback`。
- `sqlite_repo.go` 不 import `ui`；它只把 SQL 行变成结构体。
- `entity.go` 不 import `locales`：需要翻译的文案在页面层组装。

## 数据与数据库

- 数据库：`<应用根目录>/data/flowlog.db`，SQLite，由 `shared/database` 打开。
- 每个 feature 的 `schema.go` 实现 `database.Migrator`，启动时在同一个事务里依次
  执行；表的建表语句都带 `IF NOT EXISTS`，可以重复执行。
- 版本标记：`PRAGMA application_id`（`FLOG`）与 `PRAGMA user_version`。
  0.7.0 起不兼容旧数据库：发现旧库或更高版本的库时，把它改名为
  `flowlog-legacy-<时间戳>.db` 留在原处，再新建空库——不迁移旧数据，也不删除它。
- 时间存 unix 秒；只有日期语义的字段存 `2006-01-02` 文本，避免时区歧义。
- 写操作都经过 repository：多语句写入用事务，失败时内存状态不改变。

## 备份

- JSON 备份（format=1）包含设置、学记、随笔、待办、文稿仓库与链接文件。
- 旧版本（format=3）的备份不再支持，读取时给出明确提示。
- 自动备份每天首次启动时写一份到 `data/backups/`，保留份数可设置；从备份恢复前
  会先存一份“恢复前”的备份。

## 界面

- MyGo 1.0 的原生 UI：视图只创建一次，状态放信号，变化由信号驱动。
- 主题与语言在外壳统一处理：主题跟随设置与系统；语言变化时重建整棵界面，保证
  静态文案也跟着切换。
- 字号、圆角、间距只从 `shared/design` 取，不在页面里写裸数字。
- 图标与文字的对齐由 `shared/components` 统一处理（见 `IconText` 的注释）。
- 悬停与按下只改颜色/透明度，不改变布局尺寸：避免列表在鼠标移上去时跳动。

## i18n

- 文案在 `internal/shared/lang/locales/{zh-Hans,en}.json`，源语言是 zh-Hans。
- 调用生成的访问器（`locales.X()`）；新增或修改后运行：

```bash
go tool mygo generate
go tool mygo i18n check -generated
```

## 校验

```bash
gofmt -l .
go build ./...
go vet ./...
go tool mygo vet .
go test ./...
go tool mygo i18n check -generated
```
