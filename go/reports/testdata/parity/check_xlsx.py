"""Cross-check workbooks written by another engine (the Go one) against the committed `.xlsxdump.json` fixtures.

Every workbook is dumped with the same openpyxl-based dumper used to produce the fixtures (`xlsx_dump.dump_xlsx`) and
the result is compared with the committed dump. Nothing is written to the repository.
"""

import json
import sys
from collections.abc import Iterator
from pathlib import Path
from typing import Any

from xlsx_dump import dump_xlsx

MAX_COLUMN_WIDTH = 255
"""Largest column width Excel accepts; the Go engine clamps wider columns to it"""

CLAMPED_COLUMNS: frozenset[tuple[str, str, str]] = frozenset(
  {
    ('wide_and_empty', 'Wide', 'A'),
    ('formulas_and_urls', 'Tokens', 'A'),
  }
)
"""
The only tolerated differences, as `(case, sheet name, column letter)`.

Python writes a width above Excel's maximum (`1.2 * longest content`) and Go clamps it to 255. The Go value must be
exactly 255; any other value is reported as a normal difference.
"""

MAX_REPORTED_DIFFS = 10
"""Differences printed per case before the rest is summarised"""


def _is_number(value: Any) -> bool:
  """
  Tell whether a JSON value is a number (booleans are not numbers here).

  :param value: Any JSON value
  :return: `True` for `int` and `float`
  """
  return isinstance(value, int | float) and not isinstance(value, bool)


def diff_values(expected: Any, actual: Any, path: str) -> Iterator[str]:
  """
  Yield a message for every difference between two JSON values, depth first.

  Numbers are compared as floats, so `3` equals `3.0`.

  :param expected: Value of the committed fixture
  :param actual: Value dumped from the workbook under test
  :param path: Human-readable location of both values
  :return: Iterator of difference messages
  """
  if _is_number(expected) and _is_number(actual):
    if float(expected) != float(actual):
      yield f'{path}: expected {expected!r}, actual {actual!r}'
  elif isinstance(expected, dict) and isinstance(actual, dict):
    for key in expected.keys() | actual.keys():
      child = f'{path}.{key}' if path else str(key)
      if key not in actual:
        yield f'{child}: missing in actual (expected {expected[key]!r})'
      elif key not in expected:
        yield f'{child}: unexpected in actual ({actual[key]!r})'
      else:
        yield from diff_values(expected[key], actual[key], child)
  elif isinstance(expected, list) and isinstance(actual, list):
    if len(expected) != len(actual):
      yield f'{path}: expected {len(expected)} items, actual {len(actual)}'
    for index, (left, right) in enumerate(zip(expected, actual, strict=False)):
      yield from diff_values(left, right, f'{path}[{index}]')
  elif type(expected) is not type(actual) or expected != actual:
    yield f'{path}: expected {expected!r}, actual {actual!r}'


def _by_name(dump: dict[str, Any]) -> dict[str, dict[str, Any]]:
  """
  Index the sheets of a dump by name.

  :param dump: Dump of a workbook
  :return: Mapping of sheet name to its dump
  """
  return {sheet['name']: sheet for sheet in dump['sheets']}


def compare_dumps(case: str, expected: dict[str, Any], actual: dict[str, Any]) -> list[str]:
  """
  Compare two workbook dumps, applying the documented column-width clamp allow-list.

  :param case: Case name, used to look up the allow-list
  :param expected: Committed dump
  :param actual: Dump of the workbook under test
  :return: Difference messages, empty when the workbooks match
  """
  diffs: list[str] = []
  expected_names = [sheet['name'] for sheet in expected['sheets']]
  actual_names = [sheet['name'] for sheet in actual['sheets']]
  if expected_names != actual_names:
    return [f'sheet names: expected {expected_names!r}, actual {actual_names!r}']

  actual_sheets = _by_name(actual)
  for sheet in expected['sheets']:
    name = sheet['name']
    got = actual_sheets[name]
    for key in sheet.keys() | got.keys():
      if key == 'name':
        continue
      if key == 'cells':
        for ref in sheet['cells'].keys() | got['cells'].keys():
          where = f'sheet {name!r} cell {ref}'
          if ref not in got['cells']:
            diffs.append(f'{where}: missing in actual')
          elif ref not in sheet['cells']:
            diffs.append(f'{where}: unexpected in actual')
          else:
            diffs.extend(diff_values(sheet['cells'][ref], got['cells'][ref], where))
      elif key == 'columns':
        diffs.extend(_diff_columns(case, name, sheet['columns'], got['columns']))
      else:
        diffs.extend(diff_values(sheet.get(key), got.get(key), f'sheet {name!r} {key}'))
  return diffs


def _diff_columns(case: str, sheet: str, expected: dict[str, float], actual: dict[str, float]) -> list[str]:
  """
  Compare column widths, tolerating exactly the allow-listed clamped columns.

  :param case: Case name
  :param sheet: Sheet name
  :param expected: Committed widths by column letter
  :param actual: Widths of the workbook under test
  :return: Difference messages
  """
  diffs: list[str] = []
  for letter in expected.keys() | actual.keys():
    where = f'sheet {sheet!r} column {letter} width'
    if letter not in actual or letter not in expected:
      diffs.append(f'{where}: expected {expected.get(letter)!r}, actual {actual.get(letter)!r}')
      continue
    allowed = (
      (case, sheet, letter) in CLAMPED_COLUMNS
      and expected[letter] > MAX_COLUMN_WIDTH
      and float(actual[letter]) == MAX_COLUMN_WIDTH
    )
    if not allowed:
      diffs.extend(diff_values(expected[letter], actual[letter], where))
  return diffs


def check_case(case: str, expected_path: Path, xlsx_path: Path) -> list[str]:
  """
  Check one workbook against its committed dump.

  :param case: Case name
  :param expected_path: Committed `<case>.xlsxdump.json`
  :param xlsx_path: Workbook under test
  :return: Failure messages, empty when the case passes
  """
  if not xlsx_path.is_file():
    return [f'missing workbook {xlsx_path.name}']
  try:
    actual = json.loads(json.dumps(dump_xlsx(xlsx_path)))
  except Exception as error:  # noqa: BLE001 - any loader failure is a reportable defect of the workbook
    return [f'cannot load workbook: {type(error).__name__}: {error}']
  expected = json.loads(expected_path.read_text(encoding='utf-8'))
  return compare_dumps(case, expected, actual)


def run_check(fixtures_dir: Path, xlsx_dir: Path, cases: list[str]) -> int:
  """
  Check every case and print the report and the one-line summary.

  :param fixtures_dir: Directory with the committed fixtures
  :param xlsx_dir: Directory with `<case>.xlsx` written by the engine under test
  :param cases: Case names to check
  :return: Process exit code, 0 only if every case matches
  """
  failed = 0
  for case in cases:
    problems = check_case(case, fixtures_dir / f'{case}.xlsxdump.json', xlsx_dir / f'{case}.xlsx')
    if not problems:
      continue
    failed += 1
    sys.stdout.write(f'FAIL {case}: {len(problems)} difference(s)\n')
    for line in sorted(problems)[:MAX_REPORTED_DIFFS]:
      sys.stdout.write(f'  {line}\n')
    if len(problems) > MAX_REPORTED_DIFFS:
      sys.stdout.write(f'  ... and {len(problems) - MAX_REPORTED_DIFFS} more\n')
  sys.stdout.write(f'{len(cases)} cases, {failed} failed\n')
  return 1 if failed else 0
