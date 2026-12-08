# 架构规划

## 前情提要

由于前期的项目架构过于混乱，人工难以修改和复查代码，加之作者并不想让 AI 大量干涉思想。

所以该项目从 v0.7.0 版本开始重构。

## 计划

整体上使用 Feature-Sliced 垂直切片原则，按功能切分文件结构。

feature 文件夹之间平级隔离，不允许相互 import，需要共享的东西放进 shared 文件夹。

每个 feature 文件夹内部是一个同心圆，使用单层依赖。

## 架构简图

```txt
internal/
├── app/                  # 组装层（只负责启动、路由、依赖注入）
├── shared/               # 共享层
│   ├── database/         # 数据库连接
│   ├── lang/             # 多语言
│   ├── design/           # 颜色、字体、间距（纯样式）
│   ├── utils/            # 工具函数
│   └── components/       # 通用组件
├── features/             # 核心业务层（垂直切片）
│   ├── todo/             # 待办（实体、SQL、服务、UI 页面）
│   ├── note/             # 学记
│   ├── journal/          # 随笔
│   ├── markdown/         # Markdown 编辑器
│   └── settings/         # 设置
└── workspace/            # 组合层
    └── records/          # 【记录模式】大容器
        └── container.go  # 负责把 todo、note、essay 的页面组合起来，管理二级 Tab
```

边做边改，共勉。
