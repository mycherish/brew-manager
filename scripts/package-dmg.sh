#!/usr/bin/env bash
# 构建指定架构的 App，ad-hoc 签名后打包为 DMG，并生成 sha256 校验文件。
#
# 用法: scripts/package-dmg.sh <arm64|universal> [版本号] [输出目录]
# 示例: scripts/package-dmg.sh universal 1.6.0 dist
set -euo pipefail

ARCH="${1:-universal}"
OUT_DIR="${3:-dist}"

cd "$(dirname "$0")/.."

VERSION="${2:-$(node -p "require('./frontend/package.json').version")}"

case "$ARCH" in
  arm64|universal) ;;
  *) echo "错误：架构只能是 arm64 或 universal，收到 '$ARCH'" >&2; exit 1 ;;
esac

APP="build/bin/Brew-Manager.app"
DMG="$OUT_DIR/Brew-Manager-v${VERSION}-${ARCH}.dmg"

echo "==> 构建 darwin/${ARCH} · v${VERSION}"
rm -rf "$APP"                       # 清掉上一次构建，避免两个架构混在一起
wails build -platform "darwin/${ARCH}" -ldflags "-w -s" -trimpath

echo "==> 自检"
/usr/libexec/PlistBuddy -c 'Print :CFBundleShortVersionString' "$APP/Contents/Info.plist"
lipo -archs "$APP/Contents/MacOS/Brew-Manager"

# 无 Apple 开发者证书时使用 ad-hoc 签名，保证签名完整性校验可过
xattr -cr "$APP"
codesign --force --sign - "$APP"

echo "==> 制作 DMG"
STAGE="$(mktemp -d)"
mkdir -p "$STAGE/src"
cp -R "$APP" "$STAGE/src/"
ln -s /Applications "$STAGE/src/Applications"
mkdir -p "$OUT_DIR"
rm -f "$DMG" "$STAGE/raw.dmg"
# 用 makehybrid 直接成图再压缩：不需要挂载与特权，CI 与受限环境都能跑
hdiutil makehybrid -hfs -hfs-volume-name "Brew Manager" -o "$STAGE/raw.dmg" "$STAGE/src" >/dev/null
hdiutil convert "$STAGE/raw.dmg" -format UDZO -o "$DMG" >/dev/null
rm -rf "$STAGE"

( cd "$OUT_DIR" && shasum -a 256 "$(basename "$DMG")" > "$(basename "$DMG").sha256" )

echo "==> 完成"
ls -lh "$DMG" "$DMG.sha256"
