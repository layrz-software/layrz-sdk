"""Generate the embedded IANA time zone database used by the Go LCL engine.

Run from the `python/` directory so the project environment (and its pinned `tzdata` package) is used::

  cd python && uv run python -I ../go/lcl/internal/tzdb/generate_zoneinfo.py

Every zone listed by `tzdata` is read as a TZif file and written to `zoneinfo.zip` (same layout Go's `time`
package uses for ZONEINFO zips: one entry per zone name). The installed `tzdata` version is written to `VERSION`.
The output is byte-stable: entries are sorted and carry a fixed timestamp and fixed attributes.
"""

import importlib.metadata
import importlib.resources
import zipfile
from pathlib import Path

import tzdata

HERE = Path(__file__).resolve().parent
FIXED_TIMESTAMP = (1980, 1, 1, 0, 0, 0)
"""Earliest timestamp a zip entry can carry; keeps regeneration reproducible."""


def zone_names() -> list[str]:
  """
  Returns every zone name known to the installed `tzdata` package, sorted.

  :return: Sorted zone names such as `Europe/Amsterdam`.
  :rtype: list[str]
  """
  zones = importlib.resources.files('tzdata').joinpath('zones').read_text(encoding='utf-8')
  return sorted(set(zones.split()))


def read_zone(name: str) -> bytes:
  """
  Reads the TZif file of a zone from `tzdata.zoneinfo`.

  :param name: Zone name, for example `America/Mexico_City`.
  :type name: str
  :return: Raw TZif bytes.
  :rtype: bytes
  """
  return importlib.resources.files('tzdata.zoneinfo').joinpath(*name.split('/')).read_bytes()


def write_zip(destination: Path, names: list[str]) -> None:
  """
  Writes the zones to a deterministic zip archive.

  :param destination: Output file path.
  :type destination: Path
  :param names: Sorted zone names to include.
  :type names: list[str]
  :return: None
  :rtype: None
  """
  with zipfile.ZipFile(destination, 'w', compression=zipfile.ZIP_DEFLATED, compresslevel=9) as archive:
    for name in names:
      info = zipfile.ZipInfo(name, date_time=FIXED_TIMESTAMP)
      info.compress_type = zipfile.ZIP_DEFLATED
      info.external_attr = 0o644 << 16
      info.create_system = 3
      archive.writestr(info, read_zone(name))


def main() -> None:
  """
  Regenerates `zoneinfo.zip` and `VERSION` next to this script.

  :return: None
  :rtype: None
  """
  names = zone_names()
  write_zip(HERE / 'zoneinfo.zip', names)
  version = importlib.metadata.version('tzdata')
  (HERE / 'VERSION').write_text(f'{version} (IANA {tzdata.IANA_VERSION})\n', encoding='utf-8')
  print(f'wrote {len(names)} zones from tzdata {version} (IANA {tzdata.IANA_VERSION})')


if __name__ == '__main__':
  main()
