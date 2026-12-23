"""The commands of the insights package."""

import argparse
from collections.abc import Sequence


def parser() -> argparse.ArgumentParser:
    """Return the parser. Tasks T17 to T19 add the commands."""
    result = argparse.ArgumentParser(prog="insights", description=__doc__)
    result.add_argument("--version", action="version", version="insights 0.1.0")
    return result


def main(argv: Sequence[str] | None = None) -> int:
    """Run one command and return the exit code."""
    commands = parser()
    commands.parse_args(argv)
    commands.print_help()
    return 0
