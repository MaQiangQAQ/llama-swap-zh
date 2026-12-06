#!/usr/bin/env bash
# Mode A remote GPU lifecycle wrapper for llama-swap-zh gateway.
# Reuses already-healthy remote services, tolerates transient SSH tunnel hiccups
# by confirming directly on the remote host, and cleans up safely on stop.
set -euo pipefail

SVC="${1:-}"
ACTION="${2:-}"
HOLDER_PID="${3:-}"

case "$SVC" in
  vlm-vision) TUNNEL_PORT=28001; REMOTE_PORT=18001 ;;
  image-gen)  TUNNEL_PORT=28002; REMOTE_PORT=18002 ;;
  reranker)   TUNNEL_PORT=28003; REMOTE_PORT=18003 ;;
  asr)        TUNNEL_PORT=28004; REMOTE_PORT=18004 ;;
  tts)        TUNNEL_PORT=28005; REMOTE_PORT=18005 ;;
  realtime)   TUNNEL_PORT=28006; REMOTE_PORT=18006 ;;
  *)
    echo "Usage: $0 {vlm-vision|image-gen|reranker|asr|tts|realtime} {start|stop [pid]}" >&2
    exit 2
    ;;
esac

REMOTE_HOST="${LLAMA_SWAP_GPU_SSH_HOST:-gpu-worker}"
SSH_CMD=(ssh -n -o BatchMode=yes -o ConnectTimeout=10 -o ServerAliveInterval=15 -o ServerAliveCountMax=6 "$REMOTE_HOST")
HEALTH_URL="http://127.0.0.1:${TUNNEL_PORT}/health"
MAX_TUNNEL_FAILS=6
MAX_REMOTE_DEAD=2

case "$ACTION" in
  start)
    if curl -fsS --max-time 5 "$HEALTH_URL" >/dev/null 2>&1; then
      echo "[gpu-remote:${SVC}] Already healthy on 127.0.0.1:${TUNNEL_PORT}, reusing."
      EVER_HEALTHY=1
    else
      echo "[gpu-remote:${SVC}] Starting on ${REMOTE_HOST}..."
      "${SSH_CMD[@]}" "bash /srv/llama-swap-zh/services/start-${SVC}.sh"
      EVER_HEALTHY=0
    fi

    trap 'exit 0' TERM INT
    FAILS=0
    REMOTE_DEAD=0
    while true; do
      if curl -fsS --max-time 8 "$HEALTH_URL" >/dev/null 2>&1; then
        EVER_HEALTHY=1
        FAILS=0
        REMOTE_DEAD=0
      elif [ "$EVER_HEALTHY" -eq 1 ]; then
        FAILS=$((FAILS + 1))
        if [ "$FAILS" -ge 2 ]; then
          echo "[gpu-remote:${SVC}] Transient tunnel health failure (${FAILS}/${MAX_TUNNEL_FAILS}), retrying..." >&2
        fi
        if [ "$FAILS" -ge "$MAX_TUNNEL_FAILS" ]; then
          # Distinguish SSH tunnel hiccup from actual remote process death
          if "${SSH_CMD[@]}" "curl -fsS --max-time 5 http://127.0.0.1:${REMOTE_PORT}/health >/dev/null 2>&1" 2>/dev/null; then
            echo "[gpu-remote:${SVC}] Remote :${REMOTE_PORT} is STILL healthy (tunnel hiccup only); keeping wrapper alive." >&2
            FAILS=0
            REMOTE_DEAD=0
          else
            REMOTE_DEAD=$((REMOTE_DEAD + 1))
            echo "[gpu-remote:${SVC}] Remote health confirm failed (${REMOTE_DEAD}/${MAX_REMOTE_DEAD}) on ${REMOTE_HOST}:${REMOTE_PORT}." >&2
            if [ "$REMOTE_DEAD" -ge "$MAX_REMOTE_DEAD" ]; then
              echo "[gpu-remote:${SVC}] Confirmed remote :${REMOTE_PORT} is down, exiting." >&2
              exit 1
            fi
          fi
        fi
      fi
      sleep 10 &
      wait $! || exit 0
    done
    ;;
  stop)
    echo "[gpu-remote:${SVC}] Stopping on ${REMOTE_HOST}..."
    "${SSH_CMD[@]}" "bash /srv/llama-swap-zh/services/stop-${SVC}.sh" || true
    if [ -n "$HOLDER_PID" ] && kill -0 "$HOLDER_PID" 2>/dev/null; then
      kill -TERM "$HOLDER_PID" 2>/dev/null || true
    fi
    ;;
  *)
    echo "Unknown action: $ACTION" >&2
    exit 2
    ;;
esac
