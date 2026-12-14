"""Validate one continuous JSONL trace. Never combine shorter runs."""
import json
import math
import sys


def check(lines, requested):
    cycles = peak = max_fds = 0
    elapsed = cpu = 0
    complete = False
    for line in lines:
        if complete:
            raise ValueError("unexpected data after completion")
        sample = json.loads(line)
        if sample.get("completed") is True:
            end = sample["elapsed"]
            if (not cycles or sample["cycles"] != cycles or
                    sample["requested_seconds"] != requested or
                    not math.isfinite(end) or end < requested or
                    not 0 <= end - elapsed <= 30 or elapsed < requested - .01):
                raise ValueError("completion does not match the requested run")
            complete = True
            continue
        cycles += 1
        if sample["cycles"] != cycles or not 0 < sample["seconds"] - elapsed <= 30:
            raise ValueError("missing, restarted or stalled sample")
        elapsed = sample["seconds"]
        if not math.isfinite(sample["cpu_s"]) or sample["cpu_s"] < cpu:
            raise ValueError("invalid CPU counter")
        cpu = sample["cpu_s"]
        peak = max(peak, sample["rss_kib"])
        max_fds = max(max_fds, sample["fds"])
        if (sample["peak_sample_kib"] != peak or not 0 < sample["rss_kib"] <= 131072
                or not 0 < sample["fds"] <= 64):
            raise ValueError("invalid resource sample or budget exceeded")
    if not complete:
        raise ValueError("incomplete trace")
    return dict(seconds=elapsed, cycles=cycles, peak_sample_kib=peak,
                max_fds=max_fds, cpu_s=cpu)


if __name__ == "__main__":
    with open(sys.argv[1], encoding="utf-8") as trace:
        print(json.dumps(check(trace, int(sys.argv[2]))))
