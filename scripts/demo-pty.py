"""Exercise the actual demo binary on a local pseudo-terminal."""
import os
import pathlib
import sys
import tempfile
import time

import pexpect
import pyte


def exercise(binary, mode):
    with tempfile.TemporaryDirectory() as config:
        env = dict(os.environ, XDG_CONFIG_HOME=config, TERM="xterm-256color",
                   WALLUX_THEME="minimal", LANG="C.UTF-8")
        env.pop("NO_COLOR", None)
        env.pop("COLORTERM", None)
        if mode == "plain":
            env["NO_COLOR"] = "1"
        elif mode == "rgb":
            env["COLORTERM"] = "truecolor"
        elif mode == "mono":
            env["WALLUX_THEME"] = "mono"
        child = pexpect.spawn(binary, ["demo"], env=env, encoding="utf-8",
                              dimensions=(24, 80), timeout=5)
        screen = pyte.Screen(80, 24)
        stream = pyte.Stream(screen)

        def step(keys, expected):
            if keys:
                child.send(keys)
            deadline = time.monotonic() + 5
            while time.monotonic() < deadline:
                try:
                    stream.feed(child.read_nonblocking(65536, timeout=0.1))
                except pexpect.TIMEOUT:
                    if expected in "\n".join(screen.display):
                        return
            raise AssertionError((mode, keys, expected, screen.display))

        try:
            step("", "FIREWALL INVENTORY")
            step("2", "matching rules")
            step(" ", "1 marked")
            step("/", "Search /")
            step("\x1b[200~port:443\x1b[201~", "port:443")
            step("\r", "2 matching rules")
            step("5", "Connections · 3")
            step("6", "Session observations")
            step("7", "Firewall Doctor")
            step("8", "No drafts")
            step("9", "Session history")
            step("0", "Startup view")
            step("\x0b", "Command palette")
            screen.resize(12, 38)
            child.setwinsize(12, 38)
            step("ovrvw", "Open Overview")
            step("\r", "FIREWALL INVENTORY")
            child.send("q")
            child.expect(pexpect.EOF)
            child.close()
            assert child.exitstatus == 0
            print(mode, "demo OK")
        finally:
            if child.isalive():
                child.close(force=True)


if __name__ == "__main__":
    for profile in ("plain", "mono", "256", "rgb"):
        exercise(str(pathlib.Path(sys.argv[1]).resolve()), profile)
