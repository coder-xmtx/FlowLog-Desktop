# 开发与构建

## ◈ 环境要求

- Go 1.27 或更高版本
- MyGo CLI：项目已在 `go.mod` 中以 `tool` 依赖固定版本，直接用 `go tool mygo` 调用
- 构建安装包时需要 NSIS（Windows 安装器）等平台工具，详见 [MyGo 分发文档](https://mygo.run/docs/distribution)

## ◈ 开发

```bash
go tool mygo dev      # 编译、启动应用，并在 Go 代码改动后自动重启
go test ./...         # 单元测试（entity / repository / service）
go vet ./...          # 静态检查
go tool mygo vet .    # MyGo 原生 UI 检查（信号读取、元素创建位置等）
gofmt -l .            # 检查格式
```

## ◈ 目录结构

代码按 feature-slice 组织，依赖方向是单向的：

```txt
main → app → workspace → features → shared
```

```text
main.go                    入口：版本号、单实例、开窗口、事件循环
internal/app/              组装层：数据库、依赖注入、窗口、备份、更新
internal/shared/           共享层：clock / components / database / design /
                           feedback / lang（含 locales）/ platform / utils
internal/features/         业务层（互不 import）：
                           studylog 学记、journal 随笔、todo 待办、
                           documents 文稿、settings 设置、wallpaper 每日一图
internal/workspace/        组装层：标题栏、记录模式、概览页、全局弹层
```

每个 feature 内部固定分层：

```txt
entity.go       纯数据与本地逻辑
repository.go   接口契约
service.go      业务用例与内存信号
sqlite_repo.go  SQL 实现
schema.go       表结构与 Migrate
page.go         MyGo 原生 UI
```

详见 [Architecture.md](../Architecture.md)。

## ◈ 构建

```bash
go tool mygo build                 # 当前平台
go tool mygo build -platform windows/amd64,darwin/arm64
```

产物位于 `build/`。Windows 生成安装包，macOS 生成 `.app` 与 `.dmg`，Linux 生成 `.tar.gz` 与安装脚本。

版本号只有一处来源：`mygo.json` 的 `version`。`main` 会把它嵌入程序并 `SetVersion`，设置页与
更新检查都读它，`CHANGELOG.md` 里同名的 `## <版本号>` 一节会作为发布说明展示。

## ◈ 数据

0.7.0 起代码与数据库重新设计，不再兼容 0.6.x 的数据库与备份。所有内容的根目录记为“应用根目录”：

| 运行方式                        | 应用根目录                                                         |
| ------------------------------- | ------------------------------------------------------------------ |
| `go tool mygo dev` / `go run .` | 项目根目录                                                         |
| 安装后的应用                    | Windows `%APPDATA%\FlowLog`，macOS `~/Library/Application Support/FlowLog`，Linux `~/.config/FlowLog` |
| 设置了 `FLOWLOG_DATA`           | 使用该目录（测试或放到同步盘）                                     |

根目录下的布局：

| 路径                 | 内容                                             |
| -------------------- | ------------------------------------------------ |
| `data/flowlog.db`    | SQLite 数据库                                    |
| `data/backups/`      | 自动备份（JSON）                                 |
| `document/`          | 文稿模式的默认 Markdown 仓库                     |
| `cache/wallpaper/`   | 每日一图缓存，只保留最近 7 天                    |
| `window-state.json`  | 窗口位置与大小                                   |

首次启动时如果发现旧版本数据库（没有本应用的 `application_id`）或更高版本的数据库，会把它改名
为同目录下的 `flowlog-legacy-<时间戳>.db` 留在原处，再新建空库：不迁移旧数据，也不删除旧文件。

表结构：每个 feature 的 `schema.go` 自己创建表，启动时在同一个事务里依次执行。主要表：

| 表               | 内容                       |
| ---------------- | -------------------------- |
| `study_entries`  | 学记条目                   |
| `study_points`   | 学记要点                   |
| `journal_entries`| 随笔                       |
| `todos`          | 待办（含重要级）           |
| `doc_vaults`     | 文稿仓库                   |
| `doc_links`      | 链接到 FlowLog 的外部文稿  |
| `settings`       | 设置（单行）               |

**备份**：设置页可以导出 / 恢复 JSON 备份（`format=1`，包含设置、学记、随笔、待办、文稿仓库与链接）。
自动备份每天首次启动时写一份到 `data/backups/`，默认保留 14 份，可在设置里调整；恢复前会自动
再存一份“恢复前”的备份。旧版本（format=3）的备份不再支持恢复。

## ◈ 多语言

界面文案在 `internal/shared/lang/locales/zh-Hans.json`（源语言）与 `en.json`，代码里通过
`locales.Xxx()` 生成的访问器调用。新增或修改文案后：

```bash
go tool mygo generate      # 重新生成 catalog_gen.go
go tool mygo i18n check -generated
```

## ◈ 界面测试与自动化

MyGo 提供自动化插件，可以在真实窗口里截图、读取元素、点击与输入：

```bash
go build -tags e2e -o .scratch/app.exe .
# 启动时让插件监听一个 socket（Windows 用普通文件路径即可）
MYGO_AUTOMATION=.scratch/app.sock FLOWLOG_DATA=.scratch/data .scratch/app.exe

mygo-automation open --socket .scratch/app.sock
mygo-automation snapshot -i          # 读取界面元素（带 key 的控件）
mygo-automation press key=study-add --settle
mygo-automation fill key=editor-subject "计算机组成原理"
mygo-automation screenshot .scratch/shot.png
mygo-automation close
```

`mygo-automation skills` 会打印当前版本的完整用法。发布版不带 `e2e` 标签，插件不会被打包。

## ◈ 自动更新

应用使用 MyGo 的更新机制：更新包由 Ed25519 私钥签名，应用内置对应公钥，启动后自动检查、
下载、校验并替换文件，随后重启生效。

### 发布流程

1. 修改 `mygo.json` 中的 `version`，在 `CHANGELOG.md` 中补一节 `## <版本号>`。
2. 提交并打标签：`git tag v0.x.x && git push origin v0.x.x`。
3. GitHub Actions 读取该版本的 CHANGELOG 作为发布说明，创建草稿 Release，并在三个平台并行构建、上传产物。
4. 全部成功后自动发布；已安装的应用会在下次检查时看到新版本。

工作流见 [.github/workflows/release.yml](../../.github/workflows/release.yml)。

### 一次性配置

在仓库的 **Settings → Secrets and variables → Actions** 中添加：

| Secret                     | 内容                             |
| -------------------------- | -------------------------------- |
| `MYGO_UPDATER_PRIVATE_KEY` | `mygo-update.key` 文件的完整内容 |

私钥由 `go tool mygo keygen` 生成；丢失后将无法再向已安装的用户推送更新，请妥善备份。

## ◈ 已知限制

- 自动更新依赖 GitHub Releases，需要仓库公开或使用可访问的 HTTPS 地址。
- 仅支持单窗口、本地单用户数据；同一时间只允许运行一个实例。
- 文稿模式的图片只支持相对当前文稿目录的本地图片，暂不支持网络图片。
