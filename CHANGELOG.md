# 更新日志

本项目遵循 [语义化版本](https://semver.org/lang/zh-CN/)。更早的版本请见 [Releases](https://github.com/mycherish/brew-manager/releases)。

## [1.6.0] - 2026-12-01

### 新增
- **Aurora Glass 设计系统**：统一色彩 / 圆角 / 阴影 / 动效 Tokens，侧边栏、卡片、按钮、状态胶囊、搜索框、空状态全部按同一规范重绘
- **内置 SVG 图标组件** `BaseIcon`（20 个描边图标），替换全部 emoji 图标
- 概览页统计卡接入真实 **Docker 容器数量**
- GUI 应用支持「全部 / 异常」筛选；命令行工具支持「全部 / 运行中 / 已停止 / 异常」筛选
- 服务组面板直接嵌入概览页

### 变更
- 概览页移除底部「已安装软件」列表模块，页面更聚焦
- 应用最低系统版本提升至 macOS 11
- Bundle ID 变更为 `com.mycherish.brew-manager`，版本信息改为随构建注入
- 同时提供 Universal 与 Apple Silicon（arm64）两种安装包

### 修复
- Docker 容器卡片在定高列表中被压缩裁切
- 统计卡在窄窗口下布局失衡（改为 3+2 居中排布）
- 次要文字对比度不足（提升至 WCAG AA）
- 服务组卡片在窄窗口下按钮独占一行造成的空白

### 工程
- 新增 `.github/workflows/ci.yml`（推送 / PR 检查）与 `release.yml`（tag 触发自动出安装包）
- 新增 `scripts/package-dmg.sh` 打包脚本，本地与 CI 复用
- 新增 `RELEASE.md` 版本发布流程文档
