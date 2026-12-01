# 版本发布流程

> 一句话：**改版本号 → 提交推送 → 打包 → 做 DMG → 打 tag → 传 Release**。
> 全程约 10 分钟，每一步都有自检命令，跑通再进下一步。

环境：macOS + Wails CLI v2.11 + Go 1.24+ + Node 18+。

---

## 0. 一次性准备（只做一次；仓库当前**尚未**完成）

`wails.json` 缺少 `info` 段，会导致 **App「显示简介」里的版本号永远是 1.0.0**（与侧边栏显示不一致）。补上：

```json
  "info": {
    "companyName": "mycherish",
    "productName": "Brew Manager",
    "productVersion": "1.6.0",
    "copyright": "Copyright (c) 2026 xuweidong. MIT License.",
    "comments": "基于 Wails + Vue 3 的 Homebrew 管理工具"
  }
```

同时把 `build/darwin/Info.plist` 的 Bundle ID 从模板值改掉：

```xml
<key>CFBundleIdentifier</key>
<string>com.mycherish.brew-manager</string>
```

建议顺带把 `LSMinimumSystemVersion` 从 `10.13.0` 改为 `11.0`。

> 之后的每次发版，`info.productVersion` 都要跟着改（见第 2 步）。

---

## 1. 定版本号

语义化版本 `v主版本.次版本.修订号`：

| 本次改了什么 | 怎么涨 | 例子 |
| --- | --- | --- |
| 只修 bug / 文案 | 修订号 +1 | 1.5.0 → 1.5.1 |
| 新功能、UI 改版 | 次版本号 +1 | 1.5.0 → 1.6.0 |
| 不兼容变更 | 主版本号 +1 | 1.5.0 → 2.0.0 |

历史版本：v1.0.0 → v1.1.0 → v1.2.0 → v1.3.0 → v1.4.0 → v1.4.1 → v1.5.0

---

## 2. 改版本号（3 处，缺一不可）

| 位置 | 要改什么 | 不改的后果 |
| --- | --- | --- |
| `frontend/package.json` | `version` | 侧边栏、`__APP_VERSION__` 显示旧版本 |
| `frontend/package-lock.json` | 两处 `version` | 与 package.json 不一致 |
| `wails.json` | `info.productVersion` | App「显示简介」显示旧版本 |
| `frontend/package.json.md5` | 重算校验值 | wails 每次构建都重跑 `npm install`（变慢） |

一条命令搞定前三个前端文件（要求工作区干净，先提交功能代码）：

```bash
cd frontend
npm version 1.6.0 --no-git-tag-version     # 同步 package.json + package-lock.json，不建 tag、不提交
md5 -q package.json | tr -d '\n' > package.json.md5   # 重算校验文件
cd ..
```

然后手动改 `wails.json` 的 `info.productVersion` 为 `1.6.0`。

自检：

```bash
grep '"version"' frontend/package.json          # 1.6.0
grep productVersion wails.json                  # 1.6.0
md5 -q frontend/package.json | tr -d '\n'       # 与下一行一致
cat frontend/package.json.md5
```

---

## 3. 更新文档

- `README.md`：把顶部「🆕 vX.Y.Z 新功能」换成新版本段落；界面有变化就同步更新「核心特性」和截图
- `CHANGELOG.md`：加一条记录（若还没有此文件可先跳过）
- 若本次只发 arm64（不加 `-platform darwin/universal`），记得 README 的架构声明同步改

---

## 4. 提交并推送

```bash
git add -A
git commit -m "release: v1.6.0"
git push
```

---

## 5. 打包 App

> 第 5–6 步可以用脚本一条命令完成（推荐），也可以按下面步骤手动做。
> 本仓库已配置 CI：推 tag 后 `.github/workflows/release.yml` 会自动构建两个安装包并归档，
> 若此时还没有对应 Release，它也会自动创建。

```bash
scripts/package-dmg.sh universal 1.6.0    # 通用架构（Apple Silicon + Intel）
scripts/package-dmg.sh arm64 1.6.0        # 仅 Apple Silicon，体积更小
```

产物在 `dist/`：`Brew-Manager-v1.6.0-universal.dmg(.sha256)` 与 `Brew-Manager-v1.6.0-arm64.dmg(.sha256)`。

以下为手动方式：

```bash
wails build -platform darwin/universal -ldflags "-w -s" -trimpath
```

- **必须用 `wails build`**：直接 `go build` 会因缺少 `-framework UniformTypeIdentifiers` 链接失败
- `-ldflags "-w -s"` 去掉调试符号，体积约减半（17MB → 8MB，单架构实测）
- `-platform darwin/universal` 同时支持 Apple Silicon 与 Intel（不加则只有 arm64）

自检：

```bash
APP=build/bin/Brew-Manager.app
/usr/libexec/PlistBuddy -c 'Print :CFBundleShortVersionString' "$APP/Contents/Info.plist"   # 期望 1.6.0
/usr/libexec/PlistBuddy -c 'Print :CFBundleIdentifier'         "$APP/Contents/Info.plist"   # 期望 com.mycherish.brew-manager
lipo -archs "$APP/Contents/MacOS/Brew-Manager"                                              # 期望 x86_64 arm64
xattr -cr "$APP"
codesign --force --sign - "$APP"        # 无 Apple 开发者账号时用 ad-hoc 签名
```

---

## 6. 制作 DMG

**关键：用干净暂存目录。** 历史上曾把整个 `build/bin` 打进 DMG，导致安装包 129MB 且夹带了两个旧版本 DMG。

```bash
VERSION=1.6.0
STAGE=/tmp/bm-release
rm -rf "$STAGE" && mkdir -p "$STAGE"
cp -R build/bin/Brew-Manager.app "$STAGE/"
ln -s /Applications "$STAGE/Applications"

hdiutil create -volname "Brew Manager" -srcfolder "$STAGE" -format UDZO -ov \
  "build/bin/Brew-Manager-v${VERSION}-universal.dmg"

shasum -a 256 "build/bin/Brew-Manager-v${VERSION}-universal.dmg" \
  > "build/bin/Brew-Manager-v${VERSION}-universal.dmg.sha256"
```

自检（体积应 6–15MB，且目录里只有 App + Applications）：

```bash
ls -lh build/bin/*.dmg
hdiutil attach -readonly -nobrowse "build/bin/Brew-Manager-v${VERSION}-universal.dmg"
ls -la /Volumes/"Brew Manager"/
hdiutil detach /Volumes/"Brew Manager"
```

---

## 7. 打 Tag

```bash
git tag -a v1.6.0 -m "v1.6.0"
git push origin v1.6.0        # tag 必须单独推，git push 不会带上
```

---

## 8. 发布 GitHub Release

1. 打开 https://github.com/mycherish/brew-manager/releases → **Draft a new release**
2. 选择刚推上去的 tag `v1.6.0`，标题填 `v1.6.0`
3. 说明文字按下面模板填写
4. 上传附件（两种架构各一份 `.dmg` + `.sha256`；若 CI 已自动创建 Release，直接编辑说明并核对附件即可）
5. 勾选 **Set as the latest release** → **Publish release**

Release 说明模板：

```markdown
## ✨ 本次更新
- 

## 📦 安装
1. 下载 `Brew-Manager-v1.6.0-universal.dmg`（支持 Apple Silicon 与 Intel）
2. 打开 DMG，把 Brew-Manager 拖入「应用程序」
3. 首次打开若提示"无法验证开发者"：
   - 右键点击 App → 打开 → 再点一次"打开"，或
   - 终端执行：`sudo xattr -rd com.apple.quarantine /Applications/Brew-Manager.app`

## 🔐 校验
SHA256：`（粘贴 .sha256 里的值）`

## ⚠️ 已知问题
- 从源码构建请使用 `wails build`；直接 `go build` 会因缺少 `UniformTypeIdentifiers` 框架链接失败。
```

---

## 9. 发布后检查

- [ ] Release 附件可下载，体积正常（6–15MB）
- [ ] 下载后 sha256 与本地一致
- [ ] 能挂载、拖入应用程序、正常启动
- [ ] 侧边栏版本号 与「显示简介」版本号 都是新版本
- [ ] README 顶部的 Release 徽章已跳到新版本

---

## 附 A：常见坑

| 现象 | 原因 | 处理 |
| --- | --- | --- |
| 「显示简介」版本是 1.0.0 | `wails.json` 缺 `info.productVersion` | 按第 0 步补 `info` 段 |
| DMG 一百多 MB | 打包时把 `build/bin` 整个塞进去了 | 用第 6 步的干净暂存目录 |
| `go build` 报 `_OBJC_CLASS_$_UTType` | 缺 `UniformTypeIdentifiers` 框架 | 改用 `wails build` |
| 只改了版本号，wails 又跑一次 npm install | `package.json.md5` 没重算 | 执行第 2 步的 `md5` 命令 |
| tag 推不上去 | `git push` 不含 tag | `git push origin v1.6.0` |
| 用户打开提示"应用已损坏" | 未签名 + 隔离属性 | README 中的 `xattr` 说明 |
| `npm version` 报工作区不干净 | 有未提交改动 | 先提交功能代码，或加 `--force` |
| CI 运行几秒就被 cancelled，提示 `configuration 'macos-14-arm64-...' is not supported` | 该 runner 标签在本仓库会解析到不支持的 arm64 配置 | 工作流固定使用 `macos-15-intel`（可同时构建 x86_64 与交叉编译 arm64） |

---

## 附 B：一页速查

```bash
# ① 版本号（3 处）
cd frontend && npm version 1.6.0 --no-git-tag-version \
  && md5 -q package.json | tr -d '\n' > package.json.md5 && cd ..
#   再手动改 wails.json 的 info.productVersion、README 的新版本段落

# ② 提交推送
git add -A && git commit -m "release: v1.6.0" && git push

# ③ 打包
wails build -platform darwin/universal -ldflags "-w -s" -trimpath

# ④ 做 DMG（干净目录）
VERSION=1.6.0; STAGE=/tmp/bm-release
rm -rf "$STAGE" && mkdir -p "$STAGE"
cp -R build/bin/Brew-Manager.app "$STAGE/" && ln -s /Applications "$STAGE/Applications"
hdiutil create -volname "Brew Manager" -srcfolder "$STAGE" -format UDZO -ov \
  "build/bin/Brew-Manager-v${VERSION}-universal.dmg"
shasum -a 256 "build/bin/Brew-Manager-v${VERSION}-universal.dmg" \
  > "build/bin/Brew-Manager-v${VERSION}-universal.dmg.sha256"

# ⑤ tag + 推送（然后在网页上建 Release 并上传 .dmg 与 .sha256）
git tag -a v1.6.0 -m "v1.6.0" && git push origin v1.6.0
```
