#!/bin/bash
set -euo pipefail
grep -qw 'wallux.managers=1' /proc/cmdline
test "$(cat /sys/class/dmi/id/product_name)" = WalluxManagers
test "$(ls /sys/class/net)" = lo
trap 'rc=$?; if [ "$rc" -ne 0 ]; then journalctl -b -n 25 --no-pager; fi; systemctl --no-block poweroff' EXIT
export LC_ALL=C
source /etc/os-release
test "$VERSION_CODENAME" = "$2"
ip link set lo up
dpkg-query -W "$1"
case "$1" in
    ufw)
        wallux managers > /run/inactive
        ufw allow 18443/tcp
        ufw --force enable
        ufw status verbose > /run/native
        ;;
    firewalld)
        systemctl start firewalld
        firewall-cmd --state
        firewall-cmd --zone=public --add-port=18443/tcp
        firewall-cmd --permanent --new-zone=walluxtest
        firewall-cmd --list-all-zones > /run/native
        firewall-cmd --permanent --list-all-zones > /run/permanent
        grep -E "^[^[:space:]]" /run/native /run/permanent
        ;;
    *) exit 2;;
esac
nft -j list ruleset > /run/before
wallux managers | tee /run/report
nft -j list ruleset > /run/after
cmp /run/before /run/after
python3 - "$1" <<'PY'
import json
from pathlib import Path
import sys

reports = json.loads(Path("/run/report").read_text())
native = Path("/run/native").read_text().strip()
if sys.argv[1] == "ufw":
    assert json.loads(Path("/run/inactive").read_text())[0]["State"] == "inactive"
    report = reports[0]
    assert report["Status"] == native and "18443/tcp" in native
else:
    report = reports[1]
    assert report["ZoneNames"] == "different"
    for key, raw in [("Runtime", native), ("Permanent", Path("/run/permanent").read_text().strip())]:
        zones = {z["Name"]: z["Details"] for z in report[key]}
        assert set(zones) == {s.split()[0] for s in raw.splitlines() if s and not s[0].isspace()}
        assert ("walluxtest" in zones) == (key == "Permanent")
        assert ("18443/tcp" in zones["public"]) == (key == "Runtime")
        assert all(details in raw for details in zones.values())
assert report["State"] == "active" and not report.get("Warnings")
PY
echo "WALLUX_MANAGER_OK $1 $2"
