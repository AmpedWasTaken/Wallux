#!/bin/bash
set -euo pipefail
test "${GITHUB_ACTIONS:-}" = true
test "${RUNNER_ENVIRONMENT:-}" = github-hosted
suite=$1
manager=$2
case "$manager" in ufw|firewalld) ;; *) exit 2;; esac
case "$suite" in
    bookworm) mirror=https://deb.debian.org/debian; kernel=linux-image-amd64; components=main;;
    noble) mirror=https://archive.ubuntu.com/ubuntu; kernel=linux-image-generic; components=main,universe;;
    *) exit 2;;
esac
work=$(mktemp -d "$RUNNER_TEMP/manager.XXXXXX")
root="$work/root"
CGO_ENABLED=0 go build -trimpath -o "$work/wallux" ./cmd/wallux
packages="ca-certificates,systemd-sysv,libpam-systemd,udev,procps,iproute2,iptables,nftables,python3,diffutils,dbus,initramfs-tools,$kernel,$manager"
sudo debootstrap --foreign --variant=minbase --components="$components" --include="$packages" "$suite" "$root" "$mirror" > "$work/log" || {
    tail -30 "$work/log"
    sudo tail -30 "$root/debootstrap/debootstrap.log" || true
    exit 1
}
sudo unshare --net chroot "$root" /debootstrap/debootstrap --second-stage > "$work/setup" || {
    tail -30 "$work/setup"
    sudo tail -40 "$root/debootstrap/debootstrap.log" || true
    exit 1
}
sudo install -D -m 755 "$work/wallux" "$root/usr/local/bin/wallux"
sudo install -D -m 755 scripts/vm/manager-guest.sh "$root/opt/check"
sudo tee "$root/etc/systemd/system/check.service" >/dev/null <<UNIT
[Unit]
After=local-fs.target dbus.service ufw.service firewalld.service
ConditionKernelCommandLine=wallux.managers=1
[Service]
Type=oneshot
TimeoutStartSec=5min
StandardOutput=journal+console
StandardError=journal+console
ExecStart=/opt/check $manager $suite
UNIT
sudo ln -s ../check.service "$root/etc/systemd/system/multi-user.target.wants/check.service"
sudo cp "$root"/boot/vmlinuz-* "$work/linux"
sudo cp "$root"/boot/initrd.img-* "$work/initrd"
sudo chmod 644 "$work/linux" "$work/initrd"
truncate -s 5G "$work/disk"
sudo mkfs.ext4 -q -F -d "$root" "$work/disk"
timeout 450 qemu-system-x86_64 -accel tcg -cpu max -smp 2 -m 2048 -no-reboot \
    -display none -serial stdio -monitor none -nic none -smbios type=1,product=WalluxManagers \
    -drive "file=$work/disk,format=raw,if=virtio" -kernel "$work/linux" -initrd "$work/initrd" \
    -append 'root=/dev/vda rw console=ttyS0 panic=1 quiet wallux.managers=1' | tee "$work/console"
grep -q "WALLUX_MANAGER_OK $manager $suite" "$work/console"
