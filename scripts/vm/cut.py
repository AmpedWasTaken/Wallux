"""Stop only the QEMU child, without a guest shutdown or a disk sync."""
import subprocess
import sys

with subprocess.Popen(sys.argv[1:], stdout=subprocess.PIPE) as guest:
    for line in guest.stdout:
        sys.stdout.buffer.write(line)
        sys.stdout.buffer.flush()
        if b"WALLUX_CUT_POWER_NOW" in line:
            guest.kill()
            if guest.wait() != -9:
                raise RuntimeError("guest was not killed")
            break
    else:
        raise RuntimeError("missing power cut checkpoint")
