"""Drive a real demo PTY and measure process resources under repeated resizes."""
import json
import os
from pathlib import Path
import sys
import tempfile
import time

import pexpect

seconds = int(sys.argv[2])
if not 30 <= seconds <= 172800:
    raise ValueError("duration must be 30 to 172800 seconds")
sizes = [(40, 120), (30, 100), (50, 160), (24, 80), (12, 38), (66, 300)]
with tempfile.TemporaryDirectory() as config:
    env = dict(os.environ, XDG_CONFIG_HOME=config, TERM="xterm-256color",
               COLORTERM="truecolor", WALLUX_THEME="minimal", LANG="C.UTF-8")
    child = pexpect.spawn(sys.argv[1], ["demo"], env=env, dimensions=sizes[0], timeout=10)
    child.delaybeforesend = None
    proc = Path("/proc") / str(child.pid)
    try:
        child.expect_exact(b"FIREWALL INVENTORY")
        start = time.monotonic()
        cycles = peak = 0
        while time.monotonic() - start < seconds:
            child.setwinsize(*sizes[cycles % len(sizes)])
            for keys in [b"4", b"wu", b"\r", b"\x1b[F", b"\r", b"5", b"f", b"2", b"  ", b"4"]:
                child.send(keys)
                until = time.monotonic() + .2
                while time.monotonic() < until:
                    try:
                        child.read_nonblocking(65536, timeout=.035)
                    except pexpect.TIMEOUT:
                        pass
            cycles += 1
            rss = int(next(line for line in (proc/"status").read_text().splitlines()
                           if line.startswith("VmRSS")).split()[1])
            peak = max(peak, rss)
            fds = len(list((proc/"fd").iterdir()))
            ticks = (proc/"stat").read_text().rsplit(")", 1)[1].split()
            cpu = (int(ticks[11]) + int(ticks[12])) / os.sysconf("SC_CLK_TCK")
            print(json.dumps(dict(seconds=round(time.monotonic()-start, 2), cycles=cycles,
                                  rss_kib=rss, peak_sample_kib=peak, fds=fds, cpu_s=cpu)), flush=True)
            if rss > 131072 or fds > 64:
                raise RuntimeError("demo resource budget exceeded")
            if cycles % 12 == 0:
                child.setwinsize(*sizes[0])
                child.send(b"1")
                child.expect_exact(b"FIREWALL INVENTORY")
        child.setwinsize(*sizes[0])
        child.send(b"2")
        child.expect_exact(b"Rules")
        child.send(b"1")
        child.expect_exact(b"FIREWALL INVENTORY")
        child.send(b"q")
        child.expect(pexpect.EOF)
        child.close()
        if child.exitstatus != 0:
            raise RuntimeError("demo did not exit normally")
    finally:
        if child.isalive():
            child.close(force=True)
    print(json.dumps(dict(completed=True, elapsed=time.monotonic()-start,
                          requested_seconds=seconds, cycles=cycles)), flush=True)
