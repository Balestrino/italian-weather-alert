import datetime as dt
import fcntl
import json
from pathlib import Path
import subprocess
import tempfile
from types import SimpleNamespace
import unittest
from unittest.mock import patch

import storage_maintenance as sm


class StorageTests(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.directory = Path(tmp.name)
        self.now = dt.datetime(2026, 12, 1, tzinfo=sm.UTC)

    def test_complete_days(self):
        today = self.now.date()
        series = {str(today - dt.timedelta(days=i)):
                  {"used": 710 - i, "available": 290 + i, "StoredBytes": 100 - i,
                   "above_review_threshold": True} for i in range(1, 31)}
        sample = {"used": 710, "available": 290, "StoredBytes": 100}
        report = sm.summarize(sample, series, today)
        self.assertTrue(report["sustained"])
        self.assertEqual(report["net_7d"]["StoredBytes"], 7)
        self.assertEqual(report["net_30d"]["used"], 30)
        self.assertEqual(report["net_30d"]["estimated_days_free"], 290)
        self.assertIsNone(report["net_7d"]["postgres"])
        del series[str(today - dt.timedelta(days=10))]
        self.assertIsNone(sm.summarize(sample, series, today)["net_30d"]["used"])
        sample.update(used=700, available=300)
        report = sm.summarize(sample, series, today)
        self.assertFalse(report["above_review_threshold"])
        self.assertIsNone(report["net_7d"]["estimated_days_free"])

    def test_private_values_and_missing_data(self):
        with patch.object(sm, "command", side_effect=[b"12 /data", b"42 /data",
                b'{"OriginalBytes":10,"url":"private","Objects":"private"}']):
            report = sm.daily_report(None, self.directory, self.now)
        self.assertNotIn("private", json.dumps(report))
        self.assertNotIn("private", (self.directory / "samples.json").read_text())
        self.assertEqual(report["postgres"], 12288)
        with patch.object(sm, "command", side_effect=subprocess.CalledProcessError(1, "private")):
            report = sm.sample_usage(None)
        self.assertIsNone(report["rustfs"])
        self.assertIsNone(report["OriginalBytes"])

    def test_schedule(self):
        self.assertFalse(sm.check(self.directory, self.now))
        sm.write_json(self.directory / "last-success.json", {"completed": self.now.isoformat()})
        self.assertTrue(sm.check(self.directory, self.now + dt.timedelta(hours=24)))
        self.assertFalse(sm.check(self.directory, self.now + dt.timedelta(hours=26)))
        args = SimpleNamespace(action="cleanup", environment="staging")
        with patch.object(sm, "Environment"), patch.object(sm, "command") as cmd:
            cmd.return_value = b'{}'
            with self.assertRaises(RuntimeError):
                sm.run(args, self.directory)
            self.assertEqual(cmd.call_count, 1)
            cmd.return_value = b'{"Selected":3,"PolicyVersionID":1,"DeletedVersions":3,"Deferred":1,"PendingObjects":0,"FailedObjects":0,"Oversized":0}'
            self.assertEqual(len(sm.run(args, self.directory)["batches"]), 4)
            self.assertEqual(cmd.call_args.args[1:], ("admin", "/iwa", "retention-cleanup"))
            cmd.return_value = b'{"Selected":3,"PolicyVersionID":1,"FailedObjects":1}'
            with self.assertRaises(RuntimeError):
                sm.run(args, self.directory)

    def test_overlap(self):
        path = self.directory / ".local/operations/storage/development"
        path.mkdir(parents=True)
        with (path / "maintenance.lock").open("a") as lock, patch.object(sm, "ROOT", self.directory), \
                patch("sys.argv", ["storage_maintenance.py", "development", "cleanup"]), \
                patch.object(sm, "command") as cmd, patch("os.umask"):
            fcntl.flock(lock, fcntl.LOCK_EX)
            with self.assertRaises(BlockingIOError):
                sm.main()
            cmd.assert_not_called()

    def test_headroom(self):
        with patch.object(sm, "command", side_effect=[b"/dev/example 100 40 60 40% /data",
                                                      b"/dev/example 100 30 70 30% /data"]):
            self.assertEqual(sm.available(None), 60 * 1024)


if __name__ == "__main__":
    unittest.main()
