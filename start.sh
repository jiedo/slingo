#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR"

BIN="$SCRIPT_DIR/slingo"

# 默认配置
MODE="serve"
PORT="${PORT:-8080}"
BOTS="${BOTS:-sniper,brawler,dodger,interceptor,scavenger,survivor}"
TERRAIN="${TERRAIN:-hills}"
TICK="${TICK:-50ms}"
MAX_TICKS="${MAX_TICKS:-2000}"
WIND="true"
IDLE="false"
RECORD=""
OPEN_BROWSER="false"
REMOTE_BOT_NAME="remote-sniper"
EXTRA_ARGS=()

usage() {
  cat <<EOF
Slingo 投石车 AI 对战平台启动脚本

用法:
  ./start.sh [选项] [-- 额外传递给 slingo 的参数]

常用选项:
  -p, --port <端口>         HTTP 服务端口 (默认: ${PORT})
  -b, --bots <列表>         内置 AI 阵容，逗号分隔 (默认: ${BOTS})
  -t, --terrain <模式>      地形模式: hills | flat (默认: ${TERRAIN})
      --tick <间隔>         每 tick 耗时，如 50ms、0s (默认: ${TICK})
      --max-ticks <数量>    最大仿真 tick 数 (默认: ${MAX_TICKS})
      --no-wind             关闭动态风场
      --idle                服务模式启动后等待 Web UI / API 手动开局
      --headless            无头单局模式（不启动 HTTP 服务）
      --record <路径>       录制对战帧到 .jsonl 文件
      --open                启动后自动在浏览器打开 3D 观战页面
      --list-bots           列出所有可用的内置 AI 类型并退出
      --remote-bot [名称]   启动示例远程 HTTP Bot 接入服务 (默认名称: ${REMOTE_BOT_NAME})
  -h, --help                显示此帮助信息

示例:
  ./start.sh                                      # 默认启动 Web 服务 (:8080) + 5 种内置 AI 混战
  ./start.sh --open                               # 启动服务并自动打开 3D 观战页面
  ./start.sh -p 9090 -b sniper,dodger             # 指定端口和 AI 阵容
  ./start.sh --idle                               # 启动服务，等待页面配置后开局
  ./start.sh --headless --tick 0s                 # 极速无头模式跑完一局
  ./start.sh --remote-bot my-bot                  # 启动远程 Bot 连接到 http://127.0.0.1:${PORT}
  ./start.sh -- -energy-regen 0.5 -repair=false   # 透传底层 flag 给 slingo
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    -p|--port)
      PORT="$2"
      shift 2
      ;;
    -b|--bots)
      BOTS="$2"
      shift 2
      ;;
    -t|--terrain)
      TERRAIN="$2"
      shift 2
      ;;
    --tick)
      TICK="$2"
      shift 2
      ;;
    --max-ticks)
      MAX_TICKS="$2"
      shift 2
      ;;
    --no-wind)
      WIND="false"
      shift
      ;;
    --idle)
      IDLE="true"
      shift
      ;;
    --headless)
      MODE="headless"
      shift
      ;;
    --record)
      RECORD="$2"
      shift 2
      ;;
    --open)
      OPEN_BROWSER="true"
      shift
      ;;
    --list-bots)
      MODE="list-bots"
      shift
      ;;
    --remote-bot)
      MODE="remote-bot"
      if [[ $# -ge 2 && "$2" != -* ]]; then
        REMOTE_BOT_NAME="$2"
        shift 2
      else
        shift
      fi
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    --)
      shift
      EXTRA_ARGS+=("$@")
      break
      ;;
    *)
      EXTRA_ARGS+=("$1")
      shift
      ;;
  esac
done

if ! command -v go >/dev/null 2>&1; then
  echo "错误: 未检测到 go 环境，请先安装 Go。" >&2
  exit 1
fi

if [[ "$MODE" == "remote-bot" ]]; then
  SERVER_URL="http://127.0.0.1:${PORT}"
  echo "==> 启动远程 Bot (${REMOTE_BOT_NAME})，连接服务: ${SERVER_URL}"
  exec go run ./cmd/remote-bot -server "$SERVER_URL" -name "$REMOTE_BOT_NAME" "${EXTRA_ARGS[@]+"${EXTRA_ARGS[@]}"}"
fi

echo "==> 编译 slingo..."
go build -o "$BIN" ./cmd/slingo

if [[ "$MODE" == "list-bots" ]]; then
  exec "$BIN" -list-bots
fi

ARGS=(
  -bots "$BOTS"
  -terrain "$TERRAIN"
  -tick "$TICK"
  -max-ticks "$MAX_TICKS"
  -wind="$WIND"
)

if [[ -n "$RECORD" ]]; then
  ARGS+=(-record "$RECORD")
fi

if [[ "$MODE" == "serve" ]]; then
  ARGS+=(-serve ":${PORT}")
  if [[ "$IDLE" == "true" ]]; then
    ARGS+=(-idle)
  fi

  echo "==> 启动 Slingo 对战服务 (端口: ${PORT})"
  echo "    本机 2D 观战: http://127.0.0.1:${PORT}/"
  echo "    本机 3D 观战: http://127.0.0.1:${PORT}/3d"
  LAN_IP=""
  if command -v ipconfig >/dev/null 2>&1; then
    LAN_IP="$(ipconfig getifaddr en0 2>/dev/null || ipconfig getifaddr en1 2>/dev/null || true)"
  elif command -v hostname >/dev/null 2>&1; then
    LAN_IP="$(hostname -I 2>/dev/null | awk '{print $1}' || true)"
  fi
  if [[ -n "$LAN_IP" ]]; then
    echo "    局域网多人 2D: http://${LAN_IP}:${PORT}/"
    echo "    局域网多人 3D: http://${LAN_IP}:${PORT}/3d"
  fi
  echo "    AI 阵容: ${BOTS}"

  if [[ "$OPEN_BROWSER" == "true" ]]; then
    URL="http://127.0.0.1:${PORT}/3d"
    (
      sleep 1
      if command -v open >/dev/null 2>&1; then
        open "$URL"
      elif command -v xdg-open >/dev/null 2>&1; then
        xdg-open "$URL"
      fi
    ) &
  fi
else
  echo "==> 启动 Slingo 无头模式"
  echo "    AI 阵容: ${BOTS}"
fi

exec "$BIN" "${ARGS[@]}" "${EXTRA_ARGS[@]+"${EXTRA_ARGS[@]}"}"
