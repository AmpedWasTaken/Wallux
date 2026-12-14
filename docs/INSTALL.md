# Install a Wallux preview

Use Linux with a UTF-8 terminal. The demo needs no elevated permissions. A source build needs Go 1.26 or newer. Live collection depends on the local utilities in the [compatibility matrix](BACKENDS.md). An unprivileged user can use the interface even when some collectors are unavailable.

## From main

```sh
git clone https://github.com/AmpedWasTaken/Wallux.git
cd Wallux
# To test the platform changes before merge, fetch PR 27 and check out FETCH_HEAD.
# git fetch origin refs/pull/27/head && git switch --detach FETCH_HEAD
go mod verify
go build -trimpath -o wallux ./cmd/wallux
./wallux version
./wallux diagnostics
./wallux demo
```

Run `./wallux` for read-only inspection. Check the source list and warnings before interpreting the results. Only use elevated privileges on a trusted build when the host administrator authorizes them. No daemon is required to inspect local data.

## Linux artifacts

The CI run produces `wallux-linux-preview` after tests. Its archive includes versioned static Linux binaries, Debian packages for amd64 and arm64, and SHA256SUMS. These are development artifacts. There is no stable release or signing key.

To reproduce locally with Git and dpkg-deb installed, run the following from a clean checkout.

```sh
sh scripts/package-linux.sh
(cd dist && sha256sum -c SHA256SUMS)
dpkg-deb --info dist/*_amd64.deb
```

The version defaults to a development identifier based on the commit. The builder uses the commit timestamp, trimpath, disabled CGO and a fixed build ID setting. CI compares two builds of the same commit using the same toolchain. A checksum supplied with a binary detects corruption. Verify provenance separately before installation.

To test local package operations on the build architecture without touching the host database, install the fakeroot test utility in a disposable build environment. Run `fakeroot sh scripts/test-debian.sh` after building the previews. This creates a temporary dpkg root, compares installed files, checks version and help, upgrades to a test build, then removes the executable. It cannot certify native root ownership or a full distribution upgrade.

For an isolated Debian test machine, inspect the package contents first. From a fresh artifact directory with a single matching version, run the following commands.

```sh
arch=$(dpkg --print-architecture)
dpkg-deb --contents ./wallux_*_linux_${arch}.deb
sudo apt install ./wallux_*_linux_${arch}.deb
wallux diagnostics
wallux demo
```

The package installs one executable under /usr/bin. There are no maintainer scripts, service units or firewall changes. Remove the package with `sudo apt remove wallux`. Preferences, exports and snapshots are user data and remain on disk. RPM packaging and install/upgrade acceptance on real distributions are open gates.
