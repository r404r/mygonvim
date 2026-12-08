#!/usr/bin/env bash
set -euo pipefail

# Usage: scripts/linux-window-smoke.sh /path/to/mygonvim /path/to/new-artifacts-dir
# Requires GTK >= 4.14, Mesa Vulkan, Xvfb, xauth, D-Bus, xdotool and python3-pil.
export GDK_BACKEND=x11
export GSK_RENDERER=cairo
export LIBGL_ALWAYS_SOFTWARE=1
export VK_DRIVER_FILES
VK_DRIVER_FILES=$(find /usr/share/vulkan/icd.d -name 'lvp_icd*.json' -print -quit)
test -n "$VK_DRIVER_FILES"
export VK_ICD_FILENAMES="$VK_DRIVER_FILES"

exec timeout --signal=TERM --kill-after=5s 90s \
  xvfb-run -a -s '-screen 0 1280x800x24 -nolisten tcp' \
  dbus-run-session -- python3 "$(dirname "$0")/linux-window-smoke.py" "$@"
