#!/bin/bash
# Prepare an ephemeral guest on a disposable Actions runner. No forwarding,
# network card, shared directories or host credentials are passed into QEMU.
set -euo pipefail
test "${GITHUB_ACTIONS:-}" = true
test "${RUNNER_ENVIRONMENT:-}" = github-hosted
work=$(mktemp -d "$RUNNER_TEMP/wallux.XXXXXX")
root="$work/guest"

export CGO_ENABLED=0
go build -trimpath -o "$work/drill" ./internal/changes/testdata/drill
for n in 1 2; do VERSION=0~drill$n sh scripts/package-linux.sh "$work/packages"; done
sudo debootstrap --foreign --variant=minbase --include=ca-certificates,systemd-sysv,udev,iproute2,iptables,nftables,openssh-client,openssh-server,linux-image-amd64,initramfs-tools,diffutils,dmsetup,e2fsprogs bookworm "$root" https://deb.debian.org/debian > "$work/bootstrap.log" || {
    tail -30 "$work/bootstrap.log"
    sudo tail -30 "$root/debootstrap/debootstrap.log" || true
    exit 1
}
# Configure packages in a fresh network namespace, including maintainer scripts.
sudo unshare --net chroot "$root" /debootstrap/debootstrap --second-stage > "$work/setup.log" || {
    tail -30 "$work/setup.log"
    sudo tail -30 "$root/debootstrap/debootstrap.log" || true
    exit 1
}
sudo install -D -m 755 "$work/drill" "$root/usr/local/bin/wallux-drill"
sudo install -D -m 755 scripts/vm/guest.sh "$root/opt/drill/guest.sh"
sudo install -m 644 "$work"/packages/*_amd64.deb "$root/opt/drill/"
sudo chroot "$root" systemctl mask ssh.service ssh.socket
sudo tee "$root/etc/systemd/system/wallux-drill.service" >/dev/null <<'UNIT'
[Unit]
Description=Wallux disposable recovery drill
After=local-fs.target systemd-user-sessions.service nftables.service
ConditionKernelCommandLine=wallux.drill=1
[Service]
Type=oneshot
TimeoutStartSec=6min
StandardOutput=journal+console
StandardError=journal+console
ExecStart=/opt/drill/guest.sh
[Install]
WantedBy=multi-user.target
UNIT
sudo ln -s ../wallux-drill.service "$root/etc/systemd/system/multi-user.target.wants/wallux-drill.service"
sudo cp "$root"/boot/vmlinuz-* "$work/linux"
sudo cp "$root"/boot/initrd.img-* "$work/initrd"
sudo chmod 644 "$work/linux" "$work/initrd"
truncate -s 4G "$work/guest.img"
sudo mkfs.ext4 -q -F -d "$root" "$work/guest.img"
truncate -s 64M "$work/fault.img"
mkfs.ext4 -q -F -E lazy_itable_init=0,lazy_journal_init=0 "$work/fault.img"
guest=(qemu-system-x86_64 -accel tcg -cpu max -smp 2 -m 1536 -no-reboot \
    -display none -serial stdio -monitor none -nic none -smbios type=1,product=WalluxDrill \
    -drive "file=$work/guest.img,format=raw,if=virtio" -kernel "$work/linux" -initrd "$work/initrd" \
    -drive "file=$work/fault.img,format=raw,if=none,id=fault" -device virtio-blk-pci,drive=fault,serial=WalluxFault,addr=0xa \
    )
boot='root=/dev/vda rw console=ttyS0 panic=1 quiet wallux.drill=1'
timeout 480 python3 scripts/vm/cut.py "${guest[@]}" -append "$boot"
timeout 200 "${guest[@]}" -append "$boot wallux.resume=1" | tee "$work/console"
grep -q 'WALLUX_BOOT_CHECK_OK' "$work/console"
grep -q 'WALLUX_DRILL_PASSED' "$work/console"
