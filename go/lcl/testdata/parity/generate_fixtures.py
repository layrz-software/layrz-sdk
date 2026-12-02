"""Generate the Go LCL parity fixtures from the frozen reference engine.

Run from the `python/` directory so the project environment is used::

  cd python && uv run python -I ../go/lcl/testdata/parity/generate_fixtures.py

Every case of `cases.py` is executed through `reference_core.LclCore` (a verbatim copy of the pre-Go eval()-based
engine) and `cases.json` is written next to this file with the exact `perform()` string as the expectation. The
output is deterministic: the generator runs every deterministic case twice and aborts if the two runs differ.
Nothing under `python/` is touched.
"""

import importlib.metadata
import json
import sys
import warnings
from pathlib import Path
from typing import Any

sys.dont_write_bytecode = True  # keep the fixture directory free of __pycache__
HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE))

SDK_VERSION = '4.34.0'
"""SDK version recorded in every case; the reference `VERSION()` reads it through importlib.metadata."""

_original_version = importlib.metadata.version


def _frozen_version(name: str) -> str:
  """Return the frozen SDK version for layrz_sdk so VERSION() is reproducible."""
  if name == 'layrz_sdk':
    return SDK_VERSION
  return _original_version(name)


importlib.metadata.version = _frozen_version  # ty: ignore[invalid-assignment]
warnings.simplefilter('ignore')  # invalid escape sequences in scripts emit SyntaxWarning, like the original engine

from cases import ASSET, CASES, CUSTOM, PAYLOAD, PREVIOUS, SENSORS  # noqa: E402
from reference_core import LclCore  # noqa: E402

OUTPUT = HERE / 'cases.json'
"""File that receives the generated fixtures"""


def run(case: dict[str, Any]) -> str:
  """Execute one case on the reference engine and return its perform() string."""
  return LclCore(
    script=case['script'],
    sensors=case['sensors'],
    previous_sensors=case['previous_sensors'],
    payload=case['payload'],
    asset_constants=case['asset_constants'],
    custom_fields=case['custom_fields'],
  ).perform()


def main() -> None:
  """Generate `cases.json`."""
  out: list[dict[str, Any]] = []
  for index, case in enumerate(CASES):
    expected = run(case)
    nondeterministic = case.get('nondeterministic')
    if nondeterministic is None and run(case) != expected:
      raise SystemExit(f'case {index} is not deterministic: {case["script"]!r}')
    entry: dict[str, Any] = {'id': index, 'script': case['script']}
    if case['payload'] is PAYLOAD:
      entry['context'] = 'default'  # the shared dictionaries are stored once under `contexts`
    entry['sdk_version'] = SDK_VERSION
    entry['expected'] = expected
    if nondeterministic is not None:
      entry['nondeterministic'] = nondeterministic
    out.append(entry)

  contexts = {
    'default': {
      'payload': PAYLOAD,
      'sensors': SENSORS,
      'previous_sensors': PREVIOUS,
      'asset_constants': ASSET,
      'custom_fields': CUSTOM,
    }
  }
  document = {'contexts': contexts, 'cases': out}
  OUTPUT.write_text(json.dumps(document, ensure_ascii=True, separators=(',', ':')) + '\n', encoding='utf-8')
  print(f'wrote {len(out)} cases to {OUTPUT}')


if __name__ == '__main__':
  main()
