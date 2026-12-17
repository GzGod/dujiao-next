import json
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

import sync


active_hosts = sync.active_hosts


class SyncTest(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.path = Path(tmp.name) / "config"
        self.groups = [
            {"site_key": "main", "secret_key": "s1", "hosts": ["main.test"]},
            {"site_key": "sub", "secret_key": "s2", "hosts": ["old.test"]},
        ]
        self.original = "PAYMENT_IMAGE_CAPTCHA=0\n" + sync.PREFIX + "'" + json.dumps(self.groups) + "'\n"
        self.path.write_text(self.original)
        self.widget = {"name": "AIshop checkout 2", "domains": ["old.test", "manual.test"],
                       "sitekey": "sub", "secret": "s2", "mode": "managed", "clearance_level": "no_clearance"}
        self.active = {"old.test", "new.test"}
        for name, obj in [("CONFIG", self.path), ("active_hosts", lambda: self.active)]:
            p = patch.object(sync, name, obj)
            p.start()
            self.addCleanup(p.stop)
        for name in ("api", "ready", "restart"):
            p = patch.object(sync, name)
            setattr(self, name, p.start())
            self.addCleanup(p.stop)
        p = patch("sync.time.sleep")
        p.start()
        self.addCleanup(p.stop)

    def test_merge_and_duplicate(self):
        confirmed = dict(self.widget, domains=self.widget["domains"] + ["new.test"])
        self.api.side_effect = [self.widget, {}, confirmed]
        sync.sync()
        sync.sync()
        self.assertEqual(self.api.call_count, 3)
        method, url, data = self.api.call_args_list[1].args
        self.assertEqual((method, url), ("PUT", "/sub"))
        self.assertEqual(data["domains"], confirmed["domains"])
        self.assertNotIn("secret", data)
        self.assertEqual(data["clearance_level"], "no_clearance")
        self.restart.assert_called_once()
        self.ready.assert_called_once_with({"new.test": "sub"})
        self.assertIn("PAYMENT_IMAGE_CAPTCHA=0", self.path.read_text())
        self.assertEqual(self.path.stat().st_mode & 0o777, 0o600)

    def test_pending_confirmation(self):
        self.api.side_effect = [self.widget, {}, self.widget]
        with self.assertRaises(RuntimeError):
            sync.sync()
        self.restart.assert_not_called()
        self.assertEqual(self.path.read_text(), self.original)

    def test_recover_remote_only(self):
        self.widget["domains"].append("new.test")
        self.api.return_value = self.widget
        sync.sync()
        self.api.assert_called_once_with("GET", "/sub")
        self.restart.assert_called_once()

    def test_overflow_and_retry(self):
        self.widget["domains"].extend(f"s{i}.test" for i in range(8))
        new = dict(self.widget, sitekey="third", secret="s3", domains=["new.test"], name="AIshop checkout 3")
        self.api.side_effect = [self.widget, [], new, new]
        self.ready.return_value = False
        with self.assertRaises(RuntimeError):
            sync.sync()
        self.assertEqual(self.api.call_args_list[2].args[0], "POST")
        self.assertEqual(self.path.read_text(), self.original)
        self.assertEqual(self.restart.call_count, 2)
        self.ready.return_value = True
        self.api.side_effect = [self.widget, [new], new, new]
        sync.sync()
        self.assertIn("third", self.path.read_text())
        self.assertEqual(sum(c.args[0] == "POST" for c in self.api.call_args_list), 1)

    def test_failure_keeps_config(self):
        self.api.side_effect = OSError
        with self.assertRaises(OSError):
            sync.sync()
        self.assertEqual(self.path.read_text(), self.original)
        self.restart.assert_not_called()

    def test_dry_run_and_no_change(self):
        sync.sync(dry_run=True)
        self.active.remove("new.test")
        sync.sync()
        self.api.assert_not_called()
        self.restart.assert_not_called()

    def test_interrupted_activation(self):
        self.widget["domains"].append("new.test")
        self.api.return_value = self.widget
        sync.sync()
        marker = self.path.with_suffix(".sync-pending")
        marker.write_text('{"new.test":"sub"}')
        self.restart.reset_mock()
        sync.sync()
        self.restart.assert_called_once()
        self.assertFalse(marker.exists())

    def test_hostname_validation(self):
        with patch("sync.subprocess.check_output", return_value="good.test\0bad.test\nother.test\0"):
            with self.assertRaises(ValueError):
                active_hosts()


if __name__ == "__main__":
    unittest.main()
