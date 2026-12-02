"""
JSON side of the comparison: load the two exports and diff them semantically.

`main.py` puts the parity directory on `sys.path` before importing this module.
"""

import json
from pathlib import Path
from typing import Any

from check_xlsx import diff_values


def load_json(path: Path) -> Any:
  """
  Parse a JSON export.

  :param path: Path of the UTF-8 JSON file
  :return: The parsed document
  """
  return json.loads(path.read_text(encoding='utf-8'))


def compare_json(expected: Any, actual: Any) -> list[str]:
  """
  Diff two parsed documents. Numbers compare as numbers (`1768465800.0` equals `1768465800`) and key order is
  irrelevant; everything else must match exactly.

  :param expected: Document written by Python
  :param actual: Document written by Go
  :return: Sorted difference messages, empty when the documents agree
  """
  return sorted(diff_values(expected, actual, ''))
