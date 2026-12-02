"""Shared helpers for the parity fixture generator: case runner and JSON writer."""

from __future__ import annotations

import copy
import json
from collections.abc import Callable
from pathlib import Path
from typing import Any

Json = dict[str, Any]


def format_error(exc: BaseException) -> str:
  """Format an exception as ``<ExceptionClass>: <first line of message>``.

  Args:
    exc: The exception to format.

  Returns:
    The formatted error string.
  """
  lines = str(exc).splitlines()
  first = lines[0] if lines else ''
  return f'{type(exc).__name__}: {first}'


def run_case(
  name: str,
  raw_input: Json,
  fn: Callable[[Json], Json],
  nondeterministic: list[str] | None = None,
) -> Json:
  """Execute ``fn`` against a deep copy of ``raw_input`` and build a fixture record.

  The input is deep-copied before execution because some SDK validators mutate their input in place,
  and the recorded input must be exactly what Go would receive.

  Args:
    name: Case name.
    raw_input: JSON-serializable input.
    fn: Callable producing the JSON-serializable output (may raise).
    nondeterministic: Output fields that depend on the wall clock, if any.

  Returns:
    The fixture record.
  """
  recorded_input = copy.deepcopy(raw_input)
  case: Json = {'name': name, 'input': recorded_input}
  try:
    output = fn(copy.deepcopy(raw_input))
    case.update({'ok': True, 'output': output, 'error': None})
  except Exception as exc:  # noqa: BLE001 - every failure is a recorded outcome
    case.update({'ok': False, 'output': None, 'error': format_error(exc)})
  if nondeterministic:
    case['nondeterministic_fields'] = nondeterministic
  return case


def write_fixture(directory: Path, group: str, cases: list[Json]) -> tuple[int, int]:
  """Write a ``<group>.golden.json`` file and return (ok_count, error_count).

  Args:
    directory: Output directory.
    group: Entity group name used for the file name.
    cases: Fixture records.

  Returns:
    Number of successful and failed cases.
  """
  path = directory / f'{group}.golden.json'
  path.write_text(json.dumps(cases, indent=2, ensure_ascii=False, allow_nan=False) + '\n', encoding='utf-8')
  ok = sum(1 for c in cases if c['ok'])
  return ok, len(cases) - ok
