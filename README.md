# 🍺 Brew Manager

> **基于 Wails + Vue 3 构建的 macOS 原生质感 Homebrew 管理工具**

[![Wails](https://img.shields.io/badge/Built%20with-Wails-red.svg)](https://wails.io/)
[![Vue](https://img.shields.io/badge/Frontend-Vue%203-brightgreen.svg)](https://vuejs.org/)
[![Go](https://img.shields.io/badge/Backend-Go-blue.svg)](https://go.dev/)
[![Platform](https://img.shields.io/badge/Platform-macOS%2011%2B%20(Universal)-lightgrey.svg)]()
[![Release](https://img.shields.io/github/v/release/mycherish/brew-manager)](https://github.com/mycherish/brew-manager/releases)
[![Stars](https://img.shields.io/github/stars/mycherish/brew-manager)](https://github.com/mycherish/brew-manager)

`Brew Manager` 是一个为 macOS 用户打造的轻量级 Homebrew 图形界面工具。它不仅能让你一眼看清系统安装的所有 Formulae 和 Casks，还能像原生系统服务一样管理终端工具的启动与停止。

---

## 🚀 快速开始

无需编译，三步用上它：

1. **下载**：前往 [Releases](https://github.com/mycherish/brew-manager/releases) 下载对应机型的 `.dmg`——Apple Silicon 选 `arm64`（体积更小）或 `universal`，Intel Mac 选 `universal`。
2. **安装**：打开 `.dmg`，将 `Brew-Manager.app` 拖入 **Applications**；首次打开若提示“无法验证开发者”，按提示右键 App 选择“打开”（详见[安装与使用](#-安装与使用)）。
3. **运行**：启动 Brew-Manager，概览页会立即列出本机全部 Homebrew 软件、Taps 与 Docker 容器统计。

开发者想从源码编译运行？参见[从源码构建（开发者）](#-从源码构建开发者)。

---

## ✨ 核心特性

- 🖥️ **Aurora Glass 视觉**：深海蓝渐变背景 + 玻璃拟态面板，统一的设计 Tokens、SVG 图标体系与动效节奏。
- ⚡ **服务一键管理**：支持对 `brew services` 进行图形化操作（启动/停止/重启）。
- 🔍 **丝滑搜索**：实时过滤海量软件清单，瞬间找到目标。
- ⏱️ **智能刷新**：每 2 分钟自动刷新当前 tab 数据，底部进度条显示剩余时间。
- 📦 **双列表展示**：清晰区分终端工具 (Formulae) 与桌面应用 (Casks)。
- 🔌 **Tap 管理**：全面支持 Homebrew Tap 的添加、移除、更新操作，轻松管理第三方软件源。
- 🐳 **Docker 容器管理**：查看、启动、停止 Docker 容器，实时监控容器状态。
- 🚀 **LaunchPad 一键启动**：将 Brew 服务 + Docker 容器打包为服务组，批量启动/停止/重启。
- 📊 **侧边栏统计**：实时显示 GUI 应用、命令行工具、Taps、Docker 容器数量。

---

## 📸 界面预览

| 概览 | GUI 应用 | Docker 容器管理 | LaunchPad |
| :--- | :--- | :--- | :--- |
| ![](https://cdn.jsdelivr.net/gh/mycherish/imgCloud/img/20260530000844103.png) | ![](https://cdn.jsdelivr.net/gh/mycherish/imgCloud/img/20260530000944841.png) | ![](https://cdn.jsdelivr.net/gh/mycherish/imgCloud/img/20260530001159764.png) | ![](https://cdn.jsdelivr.net/gh/mycherish/imgCloud/img/20260530000716319.png) |

> 上图截于 v1.5.0；v1.6.0 起界面已改为 Aurora Glass 深色玻璃拟态风格，实际以安装后为准。

---

<details>
<summary>📜 版本更新历史（v1.3.0 – v1.6.0，点击展开）</summary>

## 🆕 v1.6.0 新功能

### 🎨 Aurora Glass 全面重设计
- 统一设计系统：色彩 / 圆角 / 阴影 / 动效 Tokens 集中在 `frontend/src/assets/main.css`
- 侧边栏、页面标题、卡片、按钮、状态胶囊、搜索框、空状态全部按同一规范重绘
- 深海蓝渐变 + 三团极光光斑背景，面板采用玻璃拟态（backdrop-filter）
- 内置 SVG 图标组件 `BaseIcon`（20 个描边图标），全量替换 emoji 图标

### 📊 概览页重构
- 5 张统计卡：已安装软件 / 命令行工具 / GUI 应用 / Taps 源 / Docker 容器（接入真实容器数）
- 服务组面板直接嵌入概览页，一屏即可批量启停
- 移除底部「已安装软件」列表模块，页面更聚焦

### 🔍 列表筛选与自适应
- GUI 应用：新增「全部 / 异常」状态筛选
- 命令行工具：新增「全部 / 运行中 / 已停止 / 异常」状态筛选
- 窄窗口（< 1180px）统计卡自动 3+2 居中排布，服务组卡片保持横排不塌陷

### 🐛 修复
- Docker 容器卡片在定高列表中被压缩裁切
- 次要文字对比度不足（提升至 WCAG AA）
- 服务组卡片在窄窗口下按钮独占一行造成的空白

---

## 🆕 v1.5.0 新功能

### 🚀 LaunchPad 一键启动面板
- 将 Brew 服务 + Docker 容器自由组合为"服务组"
- 支持批量启动/停止/重启服务组内所有服务
- 服务组配置持久化保存（JSON 文件）
- 实时显示每组运行状态（全部运行 / 部分运行 / 已停止）
- 操作结果面板逐项展示成功/失败详情
- Modal 搜索 + 分类筛选（Brew / Docker）

### 🐳 Docker 容器管理
- 查看所有 Docker 容器列表（运行状态、镜像、端口）
- 一键启动/停止容器，未安装时引导启动 Docker Desktop
- 自动轮询检测 Docker Desktop 启动完成
- 实时状态指示（运行中/已停止/暂停）
- 侧边栏实时显示容器数量徽章

### ⚡ 性能优化
- Tab 独立刷新：切换页面只请求对应数据，不再全量查询
- 后端按需接口拆分（GetBrewCasks / GetBrewFormulae / GetBrewTaps）
- 批量图标加载，减少 RPC 调用次数
- 提取公共函数（findLaunchGroup / parseDockerContainers）减少代码重复

### 🔧 Tap 管理简化
- 移除官方/第三方 Tap 分类，统一管理体验
- 批量查询优化，使用 `brew tap-info --json` 一次性获取所有 Tap 信息

---

## 🆕 v1.3.0 新功能

### 🔌 Tap 管理
- 完整的 Tap 管理界面
- 查看已安装的 Taps（官方/第三方分类）
- 添加新的 Tap
- 移除第三方 Tap（官方 Tap 保护机制）
- 批量更新所有 Taps
- Tap 详情查看（Git URL、描述）

### 🔍 软件包搜索
- 支持搜索 Formulae、Casks、Taps
- 一键安装搜索结果
- 从搜索结果直接添加第三方 Tap

### ⚡ 性能优化
- 🚀 **智能刷新**：只刷新当前 tab 数据，不刷新全量
- ⏱️ **进度条显示**：底部进度条实时显示下次刷新时间
- 📊 **侧边栏统计**：实时显示各类别数量徽章

### 🎨 UI 改进
- 侧边栏显示各类别数量统计徽章
- 专业 SVG 图标替换 Emoji
- 刷新按钮带旋转动画
- 毛玻璃效果增强

</details>

---

## 🛠️ 技术栈

| 维度 | 技术 |
| :--- | :--- |
| **框架** | [Wails v2](https://wails.io/) (Go + WebView) |
| **前端** | Vue 3 (Composition API) + Vite |
| **样式** | Aurora Glass 设计系统（Design Tokens + Glassmorphism）+ Native macOS Titlebar Inset |
| **后端** | Go (执行 brew 命令) |
| **平台** | macOS 11+（提供 Universal 与 Apple Silicon 两种安装包） |

---

## 💻 从源码构建（开发者）

### 1. 前置要求
确保你的 Mac 已安装：
- [Go](https://go.dev/dl/) (1.24+)
- [Node.js](https://nodejs.org/) & [NPM](https://www.npmjs.com/)
- [Wails CLI](https://wails.io/docs/gettingstarted/installation)
- [Homebrew](https://brew.sh/)
- macOS 11+（Apple Silicon 或 Intel）

### 2. 开发模式
```bash
# 克隆仓库
git clone https://github.com/mycherish/brew-manager.git

# 进入目录
cd brew-manager

# 启动开发服务器
wails dev
```

### 3. 构建发布版

```bash
# 通用架构（Apple Silicon + Intel）
wails build -platform darwin/universal -ldflags "-w -s" -trimpath

# 或一键产出 DMG（含 ad-hoc 签名与 sha256）
scripts/package-dmg.sh universal 1.6.0
```

从源码构建请使用 `wails build`：直接 `go build` 会因缺少 `UniformTypeIdentifiers` 框架而链接失败。

---

## 💾 安装与使用

### 下载安装

1. 前往 [Releases](https://github.com/mycherish/brew-manager/releases) 页面，按机型下载：
   - `Brew-Manager-v<版本>-universal.dmg` —— Apple Silicon 与 Intel 通用
   - `Brew-Manager-v<版本>-arm64.dmg` —— 仅 Apple Silicon，体积更小
2. 打开 `.dmg` 并将 `Brew-Manager.app` 拖入 **Applications** 文件夹。

### ⚠️ 解决“无法验证开发者”问题
由于本应用未进行 Apple 开发者签名，首次打开时可能会提示“无法验证开发者”或“应用已损坏”。请执行以下操作：

1. **右键点击**应用程序文件夹中的 `Brew-Manager`，选择 **“打开”**，在弹出的对话框中再次点击 **“打开”**。
2. 如果依然无法运行，请打开终端执行以下命令：
   ```bash
   sudo xattr -rd com.apple.quarantine /Applications/Brew-Manager.app
   ```
3. 输入开机密码后即可正常使用。

---

## 📖 使用指南

### 1. 查看软件
- **概览**：查看所有软件统计
- **GUI 应用**：查看已安装的桌面应用
- **命令行工具**：查看已安装的终端工具

### 2. 服务管理
- 点击 **启动/停止** 按钮控制服务运行状态
- 点击 **重启** 按钮重启服务
- 状态指示灯实时显示服务状态

### 3. Tap 管理
- 点击 **+ 添加 Tap** 添加第三方软件源
- 点击 **更新** 按钮更新单个 Tap
- 点击 **更新所有** 批量更新所有 Taps
- 点击 **删除** 按钮移除第三方 Tap（官方 Tap 有保护）

### 4. 软件包搜索
- 在 Taps 页面点击 **添加 Tap** 进入搜索模式
- 输入关键词搜索 Formulae、Casks、Taps
- 点击 **安装** 一键安装软件包

### 5. Docker 容器管理
- 查看所有 Docker 容器（运行中、已停止、暂停）
- 点击 **启动/停止** 按钮控制容器
- 使用搜索框过滤容器（按名称或镜像）
- 状态指示灯显示容器当前状态
- 点击刷新按钮更新容器列表

### 6. LaunchPad 一键启动
- 点击概览页 **"新建服务组"** 创建服务组
- 勾选需要管理的 Brew 服务 + Docker 容器
- 保存后在概览页即可一键启动/停止/重启整个服务组
- 卡片自动显示每组运行状态
- 操作后查看结果面板了解每项执行情况

---

## 🤝 贡献

欢迎提交 Issue 和 Pull Request！发布新版本的完整步骤见 [RELEASE.md](RELEASE.md)，CI 会自动跑构建与测试（见 `.github/workflows`）。

1. Fork 本仓库
2. 创建特性分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 开启 Pull Request

---

## 📄 许可证

MIT License

---

## 🙏 致谢

- [Wails](https://wails.io/) - 让 Go 桌面应用开发如此简单
- [Homebrew](https://brew.sh/) - macOS 包管理神器
- 所有开源贡献者

---

**如果你喜欢这个项目，欢迎 Star ⭐ 支持！**
