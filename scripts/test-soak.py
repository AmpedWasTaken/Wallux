"""Run without a terminal, using short synthetic traces."""
import json
import runpy
import unittest
from pathlib import Path

check = runpy.run_path(str(Path(__file__).with_name("check-soak.py")))["check"]


class TraceTest(unittest.TestCase):
    def test_require_complete_trace(self):
        rows = [json.dumps(dict(cycles=i, seconds=i*10, rss_kib=100,
                                peak_sample_kib=100, fds=8, cpu_s=i))
                for i in range(1, 4)]
        done = json.dumps(dict(completed=True, elapsed=30.3, cycles=3, requested_seconds=30))
        self.assertEqual(check(rows + [done], 30)["cycles"], 3)
        for trace in [rows, rows + rows + [done], rows[1:] + [done],
                      rows + [done, done], rows[:1] + [done]]:
            with self.assertRaises(ValueError):
                check(trace, 30)
        with self.assertRaises(ValueError):
            check(rows + [done], 172800)


if __name__ == "__main__":
    unittest.main()
