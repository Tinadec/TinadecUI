# TinadecUI

Tinadec 家族统一的纯黑白单色（Monochrome Zinc）UI 设计规范与多端组件库，同一仓库同时提供 **Vue 3** 与 **MyGo Native（Go）** 两个实现版本。

## 仓库结构

```text
TinadecUI/
├── vue/         # @tinadec/ui — Vue 3.6 + TypeScript UI 组件库与 TinadecUIE 布局/空间画布引擎
│   ├── src/     # 源码（engine / components / lib / styles / assets / types）
│   └── demo/    # 交互式画廊（Vite，端口 5191）
├── mygo/        # github.com/Tinadec/TinadecUI/mygo — 纯 Go（CGO_ENABLED=0）MyGo Native 组件库
├── design.md    # 跨端共享设计规范（纯黑白单色 Zinc 体系）
├── AGENTS.md    # 仓库结构与模块边界约定
└── LICENSE      # GPL-3.0-or-later
```

## 两个版本

| 目录 | 包 / 模块 | 运行时 | 文档 |
| --- | --- | --- | --- |
| [`vue/`](./vue/) | `@tinadec/ui` | Vue `3.6.0-rc.17` + Tailwind CSS v4 + `reka-ui` | [`vue/README.md`](./vue/README.md) |
| [`mygo/`](./mygo/) | `github.com/Tinadec/TinadecUI/mygo` | Go `1.27` + `github.com/egoist/mygo/ui`（`CGO_ENABLED=0`） | [`mygo/README.md`](./mygo/README.md) |

## 快速开始

### Vue 版本（`vue/`）

```bash
cd vue && npm install
npm test

# 交互式画廊
cd demo && npm install
npm run dev      # http://localhost:5191
npm run build
```

### MyGo 版本（`mygo/`）

```powershell
$env:CGO_ENABLED = '0'
cd mygo
go vet ./...
go test -v ./...
go build ./...
```

> 若在本地与 `../mygo` 源码联调，可通过 `go.work` 引入 `./mygo` 与本地 `mygo` 仓库。

## 设计规范

详见 [`design.md`](./design.md)。
