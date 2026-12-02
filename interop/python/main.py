"""
Generate the interop report with the Python SDK.

Usage: `python -I main.py <output directory>`, run inside the `python/` project so `layrz_sdk` resolves to the local
source. Writes `python_report.xlsx`, `python_report_protected.xlsx` and `python_report.json` into the directory.
The protected file uses the password in `LAYRZ_INTEROP_PASSWORD`, `layrz-interop` when it is unset or empty. That
value is a test password and is never printed.
"""

import json
import os
import sys
from pathlib import Path

sys.dont_write_bytecode = True
# `-I` keeps the script directory off `sys.path`, so the sibling modules need it added by hand
sys.path.insert(0, str(Path(__file__).resolve().parent))

from report_definition import build_report  # noqa: E402

from layrz_sdk.entities import ReportFormat  # noqa: E402

PASSWORD_ENV = 'LAYRZ_INTEROP_PASSWORD'
"""Environment variable that overrides the test password."""

DEFAULT_PASSWORD = 'layrz-interop'
"""Test password used when the variable is unset or empty."""


def _announce(path: Path) -> None:
  """
  Report a written file on standard output.

  :param path: Path of the file
  """
  sys.stdout.write(f'{path}\n')


def _password() -> str:
  """
  Read the protection password.

  :return: The password from the environment, or the default when it is unset or empty
  """
  return os.environ.get(PASSWORD_ENV) or DEFAULT_PASSWORD


def _export_xlsx(directory: Path, target: str, password: str | None) -> Path:
  """
  Export the report as XLSX and move it to a fixed name.

  :param directory: Output directory
  :param target: Final file name
  :param password: Protection password, `None` for a plain file
  :return: Final path of the file
  """
  exported = build_report().export(directory, ReportFormat.MICROSOFT_EXCEL, password=password)
  return exported.replace(directory / target)


def _export_json(directory: Path, target: str) -> Path:
  """
  Export the report as JSON with the formatting both languages share.

  :param directory: Output directory
  :param target: Final file name
  :return: Path of the file
  """
  document = build_report().export(directory, ReportFormat.JSON)
  path = directory / target
  path.write_bytes((json.dumps(document, indent=2, ensure_ascii=False) + '\n').encode('utf-8'))
  return path


def main(argv: list[str]) -> int:
  """
  Write the three Python outputs.

  :param argv: Command line, the output directory is the first argument
  :return: Process exit status
  """
  if len(argv) != 2:
    sys.stderr.write('usage: main.py <output directory>\n')
    return 2

  directory = Path(argv[1]).resolve()
  try:
    directory.mkdir(parents=True, exist_ok=True)
    _announce(_export_xlsx(directory, 'python_report.xlsx', None))
    _announce(_export_xlsx(directory, 'python_report_protected.xlsx', _password()))
    _announce(_export_json(directory, 'python_report.json'))
  except (OSError, ValueError) as error:
    sys.stderr.write(f'error: {error}\n')
    return 1

  return 0


if __name__ == '__main__':
  raise SystemExit(main(sys.argv))
