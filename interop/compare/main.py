"""
Compare the Go and Python outputs of the interop report.

Usage: `python -I main.py <output directory>`, run inside the `python/` project (it provides openpyxl and
msoffcrypto) after both generators have written their files. Python is the expected side, Go the actual one.

Exit status: 0 when every check passes, 1 when any fails, 2 on a usage error. The password is read from
`LAYRZ_INTEROP_PASSWORD` (`layrz-interop` when unset or empty) and is never printed. The only writes are the
decrypted copies, inside a temporary directory that is removed on exit.
"""

import os
import sys
import tempfile
from collections.abc import Callable
from pathlib import Path

sys.dont_write_bytecode = True
# `-I` keeps the script directory off `sys.path`; add it and the parity tooling, resolved from this file
_HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(_HERE.parents[1] / 'go' / 'reports' / 'testdata' / 'parity'))
sys.path.insert(0, str(_HERE))

from json_exports import compare_json, load_json  # noqa: E402
from workbooks import compare, decrypt, is_encrypted, load_dump  # noqa: E402

PASSWORD_ENV = 'LAYRZ_INTEROP_PASSWORD'
"""Environment variable that overrides the test password."""

DEFAULT_PASSWORD = 'layrz-interop'
"""Test password used when the variable is unset or empty."""

PLAIN = {'python': 'python_report.xlsx', 'go': 'go_report.xlsx'}
"""Plain workbooks by language."""

PROTECTED = {'python': 'python_report_protected.xlsx', 'go': 'go_report_protected.xlsx'}
"""Password-protected workbooks by language."""

JSON_FILES = {'python': 'python_report.json', 'go': 'go_report.json'}
"""JSON exports by language."""

ALL_FILES = [*PLAIN.values(), *PROTECTED.values(), *JSON_FILES.values()]
"""The six files every run needs."""

MAX_REPORTED = 20
"""Differences printed per check before the rest is summarised."""

Dump = dict[str, object]


def _say(line: str = '') -> None:
  """
  Write a line to standard output.

  :param line: Text without the newline
  """
  sys.stdout.write(f'{line}\n')


def _describe(error: Exception) -> str:
  """
  Format an exception for a report line.

  :param error: Exception raised by a loader
  :return: `Type: message`
  """
  return f'{type(error).__name__}: {error}'


def _attempt[T](label: str, action: Callable[[], T]) -> tuple[T | None, list[str]]:
  """
  Run a loader, turning any failure into a reportable message instead of a crash.

  :param label: What was being done, e.g. the file name
  :param action: Callable to run
  :return: The result and an empty list, or `None` and one message
  """
  try:
    return action(), []
  except Exception as error:  # noqa: BLE001 - an unreadable file or a wrong password is a finding, not a crash
    return None, [f'{label}: {_describe(error)}']


class Run:
  """Collects the outcome of the checks and prints each one as it completes."""

  def __init__(self) -> None:
    """Start with no checks run."""
    self.total = 0
    self.failed = 0

  def report(self, title: str, diffs: list[str]) -> None:
    """
    Print one check: a PASS/FAIL line and its differences (capped).

    :param title: Check title
    :param diffs: Differences; the check passes when empty
    """
    self.total += 1
    if diffs:
      self.failed += 1
    _say(f'{"FAIL" if diffs else "PASS"}  {self.total}. {title}')
    for line in diffs[:MAX_REPORTED]:
      _say(f'      {line}')
    if len(diffs) > MAX_REPORTED:
      _say(f'      ... and {len(diffs) - MAX_REPORTED} more')


def _missing(directory: Path, names: list[str]) -> list[str]:
  """
  List the inputs of a check that are not files.

  :param directory: Output directory
  :param names: File names the check needs
  :return: One message per missing file
  """
  return [f'missing file: {name}' for name in names if not (directory / name).is_file()]


def _check_encryption(directory: Path) -> list[str]:
  """
  Check 2: plain files unencrypted, protected files encrypted.

  :param directory: Output directory
  :return: Difference messages
  """
  diffs: list[str] = []
  expectations = [(name, False) for name in PLAIN.values()] + [(name, True) for name in PROTECTED.values()]
  for name, expected in expectations:
    path = directory / name
    if not path.is_file():
      diffs.append(f'{name}: cannot check, file missing')
      continue
    state, errors = _attempt(name, lambda path=path: is_encrypted(path))
    if errors:
      diffs.extend(errors)
    elif state != expected:
      names = {True: 'encrypted', False: 'unencrypted'}
      diffs.append(f'{name}: expected {names[expected]}, found {names[bool(state)]}')
  return diffs


def _dump(directory: Path, name: str) -> tuple[Dump | None, list[str]]:
  """
  Dump a plain workbook, reporting a missing or unloadable file.

  :param directory: Output directory
  :param name: File name
  :return: The dump and no messages, or `None` and one message
  """
  path = directory / name
  if not path.is_file():
    return None, [f'{name}: cannot load, file missing']
  return _attempt(name, lambda: load_dump(path))


def _decrypted_dump(directory: Path, name: str, password: str, scratch: Path) -> tuple[Dump | None, list[str]]:
  """
  Decrypt a protected workbook into the scratch directory and dump the copy.

  :param directory: Output directory
  :param name: Protected file name
  :param password: Password of the file
  :param scratch: Temporary directory that receives the decrypted copy
  :return: The dump and no messages, or `None` and one message
  """
  source = directory / name
  if not source.is_file():
    return None, [f'{name}: cannot decrypt, file missing']
  return _attempt(name, lambda: load_dump(decrypt(source, password, scratch / name)))


def _compare_pair(expected: Dump | None, actual: Dump | None, errors: list[str]) -> list[str]:
  """
  Diff two dumps when both exist, otherwise surface why they do not.

  :param expected: Python dump
  :param actual: Go dump
  :param errors: Loader messages collected for the pair
  :return: Difference messages
  """
  if expected is None or actual is None:
    return errors
  return compare(expected, actual)


def run_checks(directory: Path, password: str) -> int:
  """
  Run the six checks in order and print the report.

  :param directory: Output directory holding the six files
  :param password: Password of the protected workbooks
  :return: Process exit status, 0 only when every check passed
  """
  run = Run()

  run.report('All six files exist', _missing(directory, ALL_FILES))
  run.report('Plain files unencrypted, protected files encrypted', _check_encryption(directory))

  plain: dict[str, Dump | None] = {}
  plain_errors: list[str] = []
  for language, name in PLAIN.items():
    plain[language], errors = _dump(directory, name)
    plain_errors += errors
  run.report('Plain XLSX, Go vs Python', _compare_pair(plain['python'], plain['go'], plain_errors))

  with tempfile.TemporaryDirectory(prefix='layrz-interop-') as scratch:
    decrypted: dict[str, Dump | None] = {}
    decrypted_errors: list[str] = []
    for language, name in PROTECTED.items():
      decrypted[language], errors = _decrypted_dump(directory, name, password, Path(scratch))
      decrypted_errors += errors
    run.report(
      'Protected XLSX, Go vs Python (decrypted)',
      _compare_pair(decrypted['python'], decrypted['go'], decrypted_errors),
    )

  same_engine: list[str] = []
  for language in ('python', 'go'):
    expected, actual = plain[language], decrypted[language]
    if expected is None or actual is None:
      same_engine.append(f'{language}: plain or decrypted workbook unavailable (see checks 3 and 4)')
    else:
      same_engine += [f'{language}: {line}' for line in compare(expected, actual)]
  run.report('Decrypted protected workbook equals plain workbook, per language', same_engine)

  documents: dict[str, object] = {}
  json_errors = _missing(directory, list(JSON_FILES.values()))
  if not json_errors:
    for language, name in JSON_FILES.items():
      documents[language], errors = _attempt(name, lambda name=name: load_json(directory / name))
      json_errors += errors
  run.report('JSON exports, Go vs Python', json_errors or compare_json(documents['python'], documents['go']))

  _say()
  _say(f'{run.total} checks, {run.failed} failed')
  return 1 if run.failed else 0


def main(argv: list[str]) -> int:
  """
  Entry point.

  :param argv: Command line, the output directory is the first argument
  :return: Process exit status
  """
  if len(argv) != 2:
    sys.stderr.write('usage: main.py <output directory>\n')
    return 2
  directory = Path(argv[1])
  if not directory.is_dir():
    sys.stderr.write(f'error: directory not found: {directory}\n')
    return 2
  return run_checks(directory, os.environ.get(PASSWORD_ENV) or DEFAULT_PASSWORD)


if __name__ == '__main__':
  raise SystemExit(main(sys.argv))
