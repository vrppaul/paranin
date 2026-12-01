"""Cut JetBrains Mono's ExtraBold, as JetBrains released it, to the characters of a mail address.

A mail is the one text the page draws at 800 (design/tokens.yaml, mail), so a reader
fetches only the glyphs a mail can use: printable ASCII, U+0020 to U+007E, all RFC 5321
lets an address hold, a quoted local part and an address literal among them. A letter
past that range, as RFC 6531 allows, draws in the face's stand-in. Each glyph keeps its
metrics and hints, and the font its names and licence; its contextual alternates, the
code ligatures, go, since the page draws with ligatures off (web/src/ui/base.css, body).

Run in the repository's root, which the hook `cut-extrabold` does. Bare, it cuts the
released face into a temporary file and compares it with the committed cut: it exits 0
when they are the same, and 1 with one line on standard error naming the committed file
when they differ. With `--write` it writes the committed cut, as the hook
`cut-extrabold-write` does.
"""

import argparse
import sys
import tempfile
from pathlib import Path

from fontTools import subset

FONT_FOLDER = Path("design/fonts/jetbrains-mono")
RELEASED_FACE = FONT_FOLDER / "JetBrainsMono-ExtraBold.woff2"
COMMITTED_CUT = FONT_FOLDER / "JetBrainsMono-ExtraBold-ASCII.woff2"
KEPT_CHARACTERS = "U+0020-007E"
DROPPED_FEATURES = "--layout-features-=calt"
KEPT_NAME_IDS = "--name-IDs=*"
OUTPUT_FORMAT = "--flavor=woff2"
# The script needs fontTools, which only the hooks' environment holds, so the cut is written through the manual hook
WRITE_COMMAND = "pre-commit run --hook-stage manual cut-extrabold-write --all-files"


def cut(released_face: Path, cut_file: Path) -> None:
    """Write `released_face` cut to the kept characters into `cut_file`."""
    subset.main(
        [
            str(released_face),
            f"--unicodes={KEPT_CHARACTERS}",
            DROPPED_FEATURES,
            KEPT_NAME_IDS,
            OUTPUT_FORMAT,
            f"--output-file={cut_file}",
        ]
    )


def committed_cut_is_current() -> bool:
    """Tell whether the committed cut is byte for byte what the released face cuts to."""
    with tempfile.TemporaryDirectory() as folder:
        fresh_cut = Path(folder) / COMMITTED_CUT.name
        cut(RELEASED_FACE, fresh_cut)
        return fresh_cut.read_bytes() == COMMITTED_CUT.read_bytes()


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--write", action="store_true", help="write the committed cut instead of checking it")
    arguments = parser.parse_args()
    if arguments.write:
        cut(RELEASED_FACE, COMMITTED_CUT)
        return 0
    if committed_cut_is_current():
        return 0
    print(f"{COMMITTED_CUT} is not the cut of {RELEASED_FACE}: run {WRITE_COMMAND}", file=sys.stderr)
    return 1


if __name__ == "__main__":
    sys.exit(main())
