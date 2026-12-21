#!/usr/bin/env python3
"""Check that release notes hold the two statements 0019 (L1, L2, L8) requires.

Usage: check_release_notes.py FILE

FILE is the notes file in the tree (before the tag) or the release body read
back after publication (`gh release view v1.5.0 --json body --jq .body`).
Exit 0 when both statements are present; exit 1 with one line per missing
statement; exit 2 on a usage or read error.
"""

import sys

# Each statement is a name and the phrases that must all appear.
STATEMENTS = {
    "break since v1.4.0 (L1)": ("v1.4.0", "`hybrid`", "`data`", "`results_md`", "`version`"),
    "Windows risk (L2)": ("go1.27.5", "AMX", "golang/go#81238"),
}


def missing(text: str) -> list[str]:
    """Names of the statements whose phrases are not all in text."""
    return [name for name, phrases in STATEMENTS.items() if not all(p in text for p in phrases)]


def main(argv: list[str]) -> int:
    if len(argv) != 1:
        print("usage: check_release_notes.py FILE", file=sys.stderr)
        return 2
    try:
        with open(argv[0], encoding="utf-8") as f:
            text = f.read()
    except (OSError, UnicodeDecodeError) as why:
        print("check_release_notes: cannot read %s: %s" % (argv[0], why), file=sys.stderr)
        return 2
    gaps = missing(text)
    for name in gaps:
        print("check_release_notes: missing statement: %s" % name, file=sys.stderr)
    return 1 if gaps else 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
