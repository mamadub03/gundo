"""Offline checks for the build helper's credential-file parsing."""
from pathlib import Path
import tempfile
import unittest

from build_lab import read_token


class TokenFileTests(unittest.TestCase):
    def parse(self, content):
        with tempfile.TemporaryDirectory() as scratch:
            path = Path(scratch) / ".env"
            path.write_text(content, encoding="utf-8")
            return read_token(path)

    def test_plain_and_quoted(self):
        for value in ("fake_token-123", '"fake_token-123"', "'fake_token-123'"):
            with self.subTest(value=value):
                self.assertEqual(self.parse("# lab fixture\nGUNDO_LAB_TOKEN=" + value + "\n"), "fake_token-123")

    def test_rejects_missing_empty_duplicate_and_shell_syntax(self):
        for content in (
            "", "GUNDO_LAB_TOKEN=\n",
            "GUNDO_LAB_TOKEN=first\nGUNDO_LAB_TOKEN=second\n",
            "GUNDO_LAB_TOKEN=$(echo fake)\n",
            "GUNDO_LAB_TOKEN=`echo fake`\n",
            "GUNDO_LAB_TOKEN=fake token\n",
        ):
            with self.subTest(content=content), self.assertRaises(ValueError):
                self.parse(content)


if __name__ == "__main__":
    unittest.main()
