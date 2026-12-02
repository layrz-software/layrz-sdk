"""
Workbook side of the comparison: encryption state, decryption, dumping and the Go-vs-Python diff.

The dumper and the value differ are the ones of the parity tooling, used read-only. `main.py` puts that directory on
`sys.path` before importing this module.
"""

import json
from pathlib import Path
from typing import Any

import msoffcrypto
from check_xlsx import diff_values
from xlsx_dump import dump_xlsx


def is_encrypted(path: Path) -> bool:
  """
  Tell whether a file is an encrypted Office document.

  :param path: Path of the file
  :return: `True` when msoffcrypto reports the file as encrypted
  """
  with path.open('rb') as source:
    return bool(msoffcrypto.OfficeFile(source).is_encrypted())


def decrypt(source: Path, password: str, target: Path) -> Path:
  """
  Decrypt a password-protected workbook into another file.

  :param source: Encrypted workbook
  :param password: Password used to open it
  :param target: Path of the decrypted copy
  :return: `target`
  """
  with source.open('rb') as handle:
    office = msoffcrypto.OfficeFile(handle)
    office.load_key(password=password)
    with target.open('wb') as out:
      office.decrypt(out)
  return target


def load_dump(path: Path) -> dict[str, Any]:
  """
  Dump a workbook and index its sheets by name, so differences read as `sheets.<name>.cells.<ref>...`.

  :param path: Path of an unencrypted XLSX file
  :return: `{'order': [sheet names], 'sheets': {name: sheet dump without its name}}`
  """
  raw = json.loads(json.dumps(dump_xlsx(path)))
  sheets = {sheet['name']: {key: value for key, value in sheet.items() if key != 'name'} for sheet in raw['sheets']}
  return {'order': [sheet['name'] for sheet in raw['sheets']], 'sheets': sheets}


def compare(expected: dict[str, Any], actual: dict[str, Any]) -> list[str]:
  """
  Diff two indexed dumps completely, with Python as expected and Go as actual. Every sheet, key and cell is compared.

  :param expected: Dump of the expected workbook
  :param actual: Dump of the actual workbook
  :return: Sorted difference messages, empty when the dumps are identical
  """
  return sorted(diff_values(expected, actual, ''))
