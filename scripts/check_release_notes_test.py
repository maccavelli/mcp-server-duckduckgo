#!/usr/bin/env python3
"""Tests for check_release_notes.py. Prints a FAIL line per failed case and goes on."""

import os
import sys
import tempfile

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import check_release_notes as crn  # noqa: E402

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
NOTES = os.path.join(ROOT, "docs", "release-notes", "v1.5.0.md")

BREAK = "Since v1.4.0 `hybrid` is gone; `data`, `results_md` and `version` are removed.\n"
RISK = "go1.27.5 can crash on a machine with AMX (golang/go#81238).\n"


def run_file(text: str) -> int:
    with tempfile.TemporaryDirectory() as d:
        path = os.path.join(d, "notes.md")
        with open(path, "w", encoding="utf-8") as f:
            f.write(text)
        return crn.main([path])


def main() -> int:
    cases = [
        ("both statements pass", run_file(BREAK + RISK), 0),
        ("risk text missing fails", run_file(BREAK), 1),
        ("break text missing fails", run_file(RISK), 1),
        ("empty file fails", run_file(""), 1),
        ("no argument is a usage error", crn.main([]), 2),
        ("unreadable file is an error", crn.main([os.path.join(ROOT, "no-such-notes.md")]), 2),
        ("committed v1.5.0 notes pass", crn.main([NOTES]), 0),
    ]
    failed = 0
    for name, got, want in cases:
        if got != want:
            failed += 1
            print("FAIL %s: exit %d, want %d" % (name, got, want))
    print("%d case(s), %d failed" % (len(cases), failed))
    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main())
