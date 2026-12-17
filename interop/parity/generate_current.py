"""Generate golden parity fixtures from the Python ``layrz_sdk`` in this repository.

Unlike ``generate.py`` (pinned to the released 4.2.11 used by the devices service), this script
imports the package in ``python/`` so the fixtures describe the *current* data contract: Trigger,
Locator and the full Asset (nested sensors, custom fields, devices, authenticated lists).

Regenerate from the repository root with::

  cd python && uv run python -I ../interop/parity/generate_current.py

Output goes to ``go/entities/testdata/parity/{trigger,locator,asset_current,asset_constants}.golden.json`` plus
``meta_current.json``.
"""

from __future__ import annotations

import json
import sys
from importlib import metadata
from pathlib import Path

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE))  # ``-I`` drops the script directory from sys.path.

REPO_ROOT = HERE.parent.parent
OUT_DIR = REPO_ROOT / 'go' / 'entities' / 'testdata' / 'parity'
COMMAND = 'cd python && uv run python -I ../interop/parity/generate_current.py'


def main() -> None:
  """Generate every current-SDK fixture file and its meta file."""
  import cases_asset_constants
  import cases_asset_current
  import cases_locator
  import cases_trigger
  import layrz_sdk
  from common import write_fixture

  module_path = Path(layrz_sdk.__file__).resolve()
  if REPO_ROOT / 'python' not in module_path.parents:
    raise SystemExit(f'layrz_sdk imported from {module_path}, expected the repository package')

  OUT_DIR.mkdir(parents=True, exist_ok=True)
  groups = {
    'trigger': cases_trigger.build(),
    'locator': cases_locator.build(),
    'asset_current': cases_asset_current.build(),
    'asset_constants': cases_asset_constants.build(),
  }
  for group, cases in groups.items():
    ok, err = write_fixture(OUT_DIR, group, cases)
    print(f'{group}.golden.json: {len(cases)} cases, {ok} ok, {err} error')
  meta = {
    'python_version': sys.version.split()[0],
    'layrz_sdk_version': metadata.version('layrz-sdk'),
    'generation_command': COMMAND,
  }
  (OUT_DIR / 'meta_current.json').write_text(json.dumps(meta, indent=2) + '\n', encoding='utf-8')
  print(f'meta_current.json written: {meta}')


if __name__ == '__main__':
  main()
