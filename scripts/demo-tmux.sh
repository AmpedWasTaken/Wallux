#!/bin/sh
# Use a private socket and synthetic data. Never attach to a user's tmux server.
set -eu
tmp=$(mktemp -d)
mux() { tmux -S "$tmp/session" -f /dev/null "$@"; }
cleanup() {
  mux kill-server >/dev/null 2>&1 || true
  rm -rf "$tmp"
}
trap cleanup EXIT HUP INT TERM
expect_frame() {
  for attempt in $(seq 1 80); do
    if mux capture-pane -pt wallux | grep -Fq "$1"; then return 0; fi
    sleep 0.1
  done
  echo "Missing demo text $1" >&2
  mux capture-pane -pt wallux >&2
  exit 1
}
export XDG_CONFIG_HOME="$tmp" WALLUX_THEME=minimal
mux new-session -d -s wallux -x 120 -y 40 './wallux demo'
expect_frame 'FIREWALL INVENTORY'
mux send-keys -t wallux 2
expect_frame 'matching rules'
mux send-keys -t wallux Space
expect_frame '1 marked'
mux send-keys -t wallux C-k
expect_frame 'Command palette'
mux resize-window -t wallux -x 38 -y 12
mux send-keys -t wallux -l ovrvw
expect_frame 'Open Overview'
mux send-keys -t wallux Enter
expect_frame 'FIREWALL INVENTORY'
mux resize-window -t wallux -x 160 -y 50
mux send-keys -t wallux 0
expect_frame 'Startup view'
mux send-keys -t wallux q
echo "tmux demo OK"
