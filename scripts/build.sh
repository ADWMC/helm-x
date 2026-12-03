#!/usr/bin/env bash
# 构建 Linux 可执行文件：bin/helmx
#
# 与 Windows 的 build.ps1 对应，但 Linux 不需要 .syso（图标由 Wails 在运行期
# 使用内嵌 PNG，桌面集成靠 .desktop 文件，见 build/linux/）。
#
# 依赖：
#   - Go（go.mod 要求的版本）
#   - Node/npm
#   - gcc + pkg-config + libgtk-4-dev + libwebkitgtk-6.0-dev
#       Debian/Ubuntu: sudo apt install libgtk-4-dev libwebkitgtk-6.0-dev build-essential pkg-config
#       Fedora:        sudo dnf install gtk4-devel webkitgtk6.0-devel gcc pkgconf-pkg-config
#       Arch:          sudo pacman -S gtk4 webkitgtk-6.0 base-devel pkgconf
#   - wails3（用于生成前端绑定；缺失时若已有 frontend/bindings 也可继续）
#
# 用法：
#   bash scripts/build.sh
#   HELMX_ASSET_KEY=... bash scripts/build.sh   # 与运行期保持同一个密钥
#
# 产物：bin/helmx（GUI 子系统；命令行子命令同样可用）

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

log() { printf '\033[1m[%s]\033[0m %s\n' "$1" "$2"; }

# ── 0. 依赖检查 ──
log 1/4 "检查构建依赖"
if ! command -v go >/dev/null 2>&1; then
  echo "错误：未找到 go。请安装 Go 并加入 PATH。" >&2
  exit 1
fi
if ! command -v npm >/dev/null 2>&1; then
  echo "错误：未找到 npm（需要 Node.js 来构建前端）。" >&2
  exit 1
fi
if command -v pkg-config >/dev/null 2>&1; then
  for m in gtk4 webkitgtk-6.0; do
    if ! pkg-config --exists "$m"; then
      echo "错误：缺少 $m 开发库。Debian/Ubuntu 可执行：" >&2
      echo "  sudo apt install libgtk-4-dev libwebkitgtk-6.0-dev build-essential pkg-config" >&2
      exit 1
    fi
  done
else
  echo "警告：未找到 pkg-config；若编译失败，请安装 GTK4/WebKitGTK 开发包。" >&2
fi

# ── 1. 生成前端绑定（有 wails3 时）──
if command -v wails3 >/dev/null 2>&1; then
  log 2/4 "生成 Wails 前端绑定"
  wails3 generate bindings -clean=true -time-type=Date
elif [ ! -d frontend/bindings ]; then
  echo "错误：未找到 wails3，且 frontend/bindings 不存在。" >&2
  echo "请安装 wails3（go install github.com/wailsapp/wails/v3/cmd/wails3@latest）后重试。" >&2
  exit 1
else
  log 2/4 "未找到 wails3，复用现有 frontend/bindings"
fi

# ── 2. 前端构建 ──
log 3/4 "前端构建（vue-tsc + vite）"
if [ ! -d frontend/node_modules ]; then
  (cd frontend && npm install)
fi
(cd frontend && npm run build)

# ── 3. Go 构建 ──
log 4/4 "链接 bin/helmx"
mkdir -p bin
CGO_ENABLED=1 go build \
  -tags production \
  -trimpath -buildvcs=false \
  -ldflags '-w -s' \
  -o bin/helmx .

echo
echo "完成：bin/helmx"
echo "运行：./bin/helmx            # 桌面窗口"
echo "      ./bin/helmx verify     # 自检"
echo "      ./bin/helmx proxy      # 无窗口代理"