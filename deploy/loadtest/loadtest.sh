#!/usr/bin/env bash
# super-meeting 부하테스트 러너
#
# LiveKit SFU 미디어 부하를 lk(livekit-cli) load-test로 시뮬레이션하고,
# 그 동안 dev-livekit-1 컨테이너의 CPU/메모리/네트워크를 샘플링한다.
# lk는 dev_default 네트워크에서 실행해 SFU(7880)와 RTC UDP에 컨테이너 간 직접 도달한다.
#
# 사용: ./loadtest.sh <scenario-name> <duration> -- <lk load-test flags...>
# 예:   ./loadtest.sh audio-100 25s -- --audio-publishers 100
#       ./loadtest.sh webinar-150 25s -- --video-publishers 1 --subscribers 150
#
# 결과: $OUTDIR/lt-<name>.log (lk 출력), lt-<name>.stats (SFU 샘플), 요약 stdout.
set -uo pipefail

LK_IMAGE=livekit/livekit-cli:latest
NET=dev_default
SFU_CONTAINER=dev-livekit-1
URL=ws://livekit:7880
KEY=devkey
SECRET=devsecret-at-least-32-chars-long-xxxxx
OUTDIR="${OUTDIR:-/private/tmp/claude-501/-Users-nathan-workspace-my-app-super-meeting/cc469bd9-ee52-4cb6-9bbb-7bece7e8c218/scratchpad/loadtest}"
mkdir -p "$OUTDIR"

NAME="$1"; DURATION="$2"; shift 2
[ "$1" = "--" ] && shift
LOG="$OUTDIR/lt-$NAME.log"; STATS="$OUTDIR/lt-$NAME.stats"

# SFU 컨테이너 자원 샘플러 (백그라운드). --no-stream 1회 ~1.5s.
( for _ in $(seq 1 60); do
    docker stats --no-stream --format '{{.CPUPerc}}|{{.MemUsage}}|{{.NetIO}}' "$SFU_CONTAINER" 2>/dev/null
  done ) > "$STATS" &
SPID=$!

echo "▶ [$NAME] lk load-test $* (duration=$DURATION)"
docker run --rm --network "$NET" \
  -e LIVEKIT_URL="$URL" -e LIVEKIT_API_KEY="$KEY" -e LIVEKIT_API_SECRET="$SECRET" \
  "$LK_IMAGE" load-test --room "lt-$NAME" --duration "$DURATION" "$@" > "$LOG" 2>&1

kill "$SPID" 2>/dev/null; wait "$SPID" 2>/dev/null

# 요약: 연결 성공/실패, lk 요약 표, SFU 피크 CPU/메모리/net
PUBS=$(grep -c "publishing .* track" "$LOG" 2>/dev/null)
ERRS=$(grep -ciE "error|failed|could not|timeout" "$LOG" 2>/dev/null)
PEAKCPU=$(awk -F'|' '{gsub("%","",$1); if($1+0>m)m=$1+0} END{printf "%.0f%%", m}' "$STATS" 2>/dev/null)
LASTNET=$(tail -1 "$STATS" 2>/dev/null | awk -F'|' '{print $3}')
LASTMEM=$(tail -1 "$STATS" 2>/dev/null | awk -F'|' '{print $2}')
echo "  연결(track publish 로그): $PUBS | 에러성 라인: $ERRS"
echo "  SFU 피크 CPU: ${PEAKCPU:-n/a} | 종료시 Mem: ${LASTMEM:-n/a} | NetI/O: ${LASTNET:-n/a}"
echo "  로그: $LOG"
