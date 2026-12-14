#!/bin/bash
# Executed exclusively by the disposable guest service, never on a runner.
set -euo pipefail
grep -qw 'wallux.drill=1' /proc/cmdline
test "$(cat /sys/class/dmi/id/product_name)" = WalluxDrill
test "$(ls /sys/class/net)" = lo
trap 'rc=$?; if [ "$rc" -ne 0 ]; then echo "WALLUX_DRILL_FAILED line $LINENO"; journalctl -b --no-pager -n 40; fi; systemctl --no-block poweroff' EXIT
ip link set lo up
# A separate local client namespace exercises the guest INPUT path. Neither
# endpoint has an external interface or a default route.
ip netns add client
ip link add wallux0 type veth peer name client0 netns client
ip address add 192.0.2.1/30 dev wallux0
ip link set wallux0 up
ip -n client address add 192.0.2.2/30 dev client0
ip -n client link set client0 up
ip -n client link set lo up
if grep -qw 'wallux.resume=1' /proc/cmdline; then
    systemctl is-active --quiet nftables
    wallux recovery boot | tee /run/report
    grep -q '"PreviousBoot": true' /run/report
    grep -q '"Comparison": "matches"' /run/report
    nft -j list ruleset > /run/observed
    cmp /opt/drill/baseline /run/observed
    wallux diagnostics | grep -q 'unresolved transaction'
    # A different policy must be reported and left untouched.
    nft add chain inet wallux extra
    nft -j list ruleset > /run/changed
    wallux recovery boot | tee /run/check
    grep -q '"Comparison": "different"' /run/check
    nft -j list ruleset > /run/after
    cmp /run/changed /run/after
    echo WALLUX_BOOT_CHECK_OK
else
for pkg in /opt/drill/*.deb; do
    dpkg -i "$pkg"
    test "$(stat -c '%u:%g:%a' /usr/bin/wallux)" = 0:0:755
    test "$(wallux version)" = "wallux $(dpkg-deb -f "$pkg" Version)"
done
echo WALLUX_GUEST_PACKAGES_OK
fi
ssh-keygen -A
install -d -m 700 /root/.ssh
ssh-keygen -q -t ed25519 -N '' -f /run/drill-key
cp /run/drill-key.pub /root/.ssh/authorized_keys
install -d -m 755 /run/sshd
/usr/sbin/sshd -f /dev/null -o UsePAM=yes -o ListenAddress=192.0.2.1 -o PasswordAuthentication=no -o KbdInteractiveAuthentication=no -o PermitRootLogin=prohibit-password -p 2222
printf '[192.0.2.1]:2222 %s\n' "$(cat /etc/ssh/ssh_host_ed25519_key.pub)" > /run/known_hosts
client=(ip netns exec client ssh -p 2222 -o ConnectTimeout=8 -o BatchMode=yes -o HostKeyAlgorithms=ssh-ed25519 -o UserKnownHostsFile=/run/known_hosts -i /run/drill-key)
access() {
    "${client[@]}" root@192.0.2.1 'wallux version'
}
access
if grep -qw 'wallux.resume=1' /proc/cmdline; then
    dpkg --remove wallux
    test ! -e /usr/bin/wallux
    echo WALLUX_DRILL_PASSED
    exit 0
fi
nft add table inet wallux
nft 'add chain inet wallux input { type filter hook input priority 10; policy accept; }'
nft -j list ruleset > /run/baseline
phase() {
    wallux recovery status "$id" > /run/phase
    sed -n 's/.*"Phase": "\([^"]*\)".*/\1/p' /run/phase
}
wait_for_phase(){
    local deadline=$((SECONDS + $2))
    while [ "$SECONDS" -lt "$deadline" ]; do
        current=$(phase)
        if [ "$current" = "$1" ]; then return 0; fi
        case "$current" in
            failed|kept) break;;
            rollback-failed)
                # The last failure stays visible until systemd retries after
                # we restore nft. Only this test expects that transition.
                if [ "$scenario" != missing-backend ] || [ "$1" != rolled-back ]; then break; fi
                ;;
        esac
        sleep 1
    done
    cat /run/phase
    return 1
}
cp /run/baseline /opt/drill/baseline
nft list table inet wallux > /etc/nftables.conf
systemctl enable nftables
sync
# Only the disposable secondary disk can receive an injected I/O failure.
evidence=/var/lib/wallux-recovery
install -d -m 700 "$evidence"
fault_disk=/dev/disk/by-id/virtio-WalluxFault
test "$(readlink -f "$fault_disk")" = /dev/vdb
test "$(blockdev --getsz "$fault_disk")" = 131072
for scenario in readonly full ioerror restart missing-backend disconnect powercut; do
    case "$scenario" in
        readonly)
            mount -t tmpfs -o ro,mode=0700 tmpfs "$evidence"
            expected='read-only file system'
            ;;
        full)
            mount -t tmpfs -o size=1M,mode=0700 tmpfs "$evidence"
            dd if=/dev/zero of="$evidence/fill" bs=1M count=1 status=none
            expected='no space left on device'
            ;;
        ioerror)
            dmsetup create walluxfault --table "0 131072 linear $fault_disk 0"
            mount -o noatime /dev/mapper/walluxfault "$evidence"
            chmod 700 "$evidence"
            wallux snapshot create "$evidence/previous"
            wallux recovery boot | grep -q "no pending record"
            sync
            dmsetup suspend walluxfault
            dmsetup load walluxfault --table '0 131072 error'
            dmsetup resume walluxfault
            expected='input/output error|read-only file system'
            ;;
    esac
    echo "Starting $scenario"
    : > /run/terminal
    "${client[@]}" -tt root@192.0.2.1 /usr/local/bin/wallux-drill > /run/terminal 2>&1 &
    client_pid=$!
    for _ in {1..45}; do
        id=$(tr -d '\r' < /run/terminal | grep -Ex '[0-9a-f]{32}' || true)
        if [ -n "$id" ]; then break; fi
        kill -0 "$client_pid" || break
        sleep 1
    done
    if ! [[ "$id" =~ ^[0-9a-f]{32}$ ]]; then cat /run/terminal; exit 1; fi
    case "$scenario" in
        readonly|full|ioerror)
            wait_for_phase failed 45
            cat /run/phase
            grep -q 'Cannot persist boot evidence' /run/phase
            grep -Ei "$expected" /run/phase
            kill -KILL "$client_pid"
            wait "$client_pid" || true
            if wallux snapshot create "$evidence/new" 2>/run/snapshot-error; then exit 1; fi
            grep -Ei "$expected" /run/snapshot-error
            if [ "$scenario" = ioerror ]; then
                dmsetup suspend --noflush walluxfault
                dmsetup load walluxfault --table "0 131072 linear $fault_disk 0"
                dmsetup resume walluxfault
                wallux snapshot verify "$evidence/previous" | grep checksum-verified
            fi
            test ! -e "$evidence/new"
            umount "$evidence"
            if [ "$scenario" = ioerror ]; then dmsetup remove walluxfault; fi
            nft -j list ruleset > /run/observed
            cmp /run/baseline /run/observed
            access
            echo "WALLUX_STORAGE_OK $scenario"
            continue
            ;;
    esac
    wait_for_phase awaiting 45
    nft -j list ruleset | grep -F "wallux:$id:0" >/dev/null
    if [ "$scenario" = powercut ]; then
        test -s /var/lib/wallux-recovery/pending.json
        echo WALLUX_CUT_POWER_NOW
        sleep 120
        exit 1
    fi
    kill -KILL "$client_pid"
    wait "$client_pid" || true
    access
    if [ "$scenario" != disconnect ]; then
        if [ "$scenario" = missing-backend ]; then
            # Only in the throwaway guest. The transaction is already verified.
            nft_bin=$(command -v nft)
            mv "$nft_bin" "$nft_bin.drill"
        fi
        systemctl kill --kill-whom=main --signal=KILL "wallux-recovery-$id.service"
        if [ "$scenario" = missing-backend ]; then
            wait_for_phase rollback-failed 30
            grep -q 'nft unavailable' /run/phase
            mv "$nft_bin.drill" "$nft_bin"
        fi
        wait_for_phase rolled-back 35
    else
        start=$SECONDS
        wait_for_phase rolled-back 125
        test $((SECONDS-start)) -ge 60
    fi
    nft -j list ruleset > /run/observed
    cmp /run/baseline /run/observed
    access
    echo "WALLUX_RECOVERY_OK $scenario"
done
exit 1
