#!/usr/bin/env bash
set -euo pipefail

port="${1:-8000}"

if ! [[ "$port" =~ ^[0-9]+$ ]] || (( port < 1 || port > 65535 )); then
  echo "Usage: $0 [port (1-65535)]" >&2
  exit 2
fi

pids=()
cleanup() {
  for pid in "${pids[@]}"; do
    kill "$pid" 2>/dev/null || true
  done
  for pid in "${pids[@]}"; do
    wait "$pid" 2>/dev/null || true
  done
}
trap cleanup EXIT INT TERM

for n in 1 2; do
  python3 -u -c '
import socket, sys, time
port = int(sys.argv[1])
s = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
s.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEPORT, 1)
s.bind(("0.0.0.0", port))
s.listen()
print(f"PID {__import__(\"os\").getpid()} listening on port {port}", flush=True)
time.sleep(86400)
' "$port" &
  pids+=("$!")
done

# Keep both listeners alive until Ctrl+C.
wait
