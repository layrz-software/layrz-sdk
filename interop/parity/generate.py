"""Generate golden parity fixtures from Python ``layrz_sdk`` 4.2.11.

The Go SDK tests consume the produced files to prove behavioural parity with the Python SDK used in
production by layrz-kafka-devices-service.

Regenerate from the repository root with::

  /home/mochi/Projects/layrz-kafka-devices-service/.venv/bin/python -I interop/parity/generate.py

Output goes to ``go/entities/testdata/parity/*.golden.json`` plus ``meta.json``.
"""

from __future__ import annotations

import json
import sys
from importlib import metadata
from pathlib import Path

EXPECTED_SDK = '4.2.11'
HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE))  # ``-I`` drops the script directory from sys.path.

REPO_ROOT = HERE.parent.parent
OUT_DIR = REPO_ROOT / 'go' / 'entities' / 'testdata' / 'parity'
COMMAND = '<venv python> -I interop/parity/generate.py'


def check_environment() -> dict[str, str]:
  """Verify layrz_sdk is exactly the expected version and not the repo's own package.

  Returns:
    Version metadata for the meta file.
  """
  sdk_version = metadata.version('layrz-sdk')
  if sdk_version != EXPECTED_SDK:
    raise SystemExit(f'layrz-sdk {sdk_version} found, expected {EXPECTED_SDK}')
  import layrz_sdk
  import shapely

  module_path = Path(layrz_sdk.__file__).resolve()
  if REPO_ROOT / 'python' in module_path.parents:
    raise SystemExit(f'layrz_sdk imported from the repo ({module_path}), not the installed 4.2.11')
  return {
    'python_version': sys.version.split()[0],
    'layrz_sdk_version': sdk_version,
    'shapely_version': shapely.__version__,
  }


def main() -> None:
  """Generate every fixture file and the meta file, printing a per-file summary."""
  meta = check_environment()
  import cases_asset
  import cases_device
  import cases_message
  import cases_modbus
  from common import write_fixture

  OUT_DIR.mkdir(parents=True, exist_ok=True)
  groups = {
    'device': cases_device.build(),
    'device_message': cases_message.build() + cases_message.build_messageid(),
    'asset': cases_asset.build_asset(),
    'asset_message': cases_asset.build_asset_message(),
    'modbus_wait': cases_modbus.build(),
  }
  for group, cases in groups.items():
    ok, err = write_fixture(OUT_DIR, group, cases)
    print(f'{group}.golden.json: {len(cases)} cases, {ok} ok, {err} error')
  meta['generation_command'] = COMMAND
  (OUT_DIR / 'meta.json').write_text(json.dumps(meta, indent=2) + '\n', encoding='utf-8')
  print(f'meta.json written: {meta}')


if __name__ == '__main__':
  main()
