"""AssetConstants fixture cases (current repository Python SDK)."""

from __future__ import annotations

from layrz_sdk.entities.asset_constants import AssetConstants

from common import Json, run_case


def _validate(row: Json) -> Json:
  """Validate an AssetConstants payload and dump it by alias."""
  return AssetConstants.model_validate(row).model_dump(mode='json', by_alias=True)


def build() -> list[Json]:
  """Build all AssetConstants cases.

  Returns:
    The list of fixture records.
  """
  rows: list[tuple[str, Json]] = [
    ('defaults', {}),
    ('full', {'distance_traveled': 1234.5, 'primary_device': 'abc', 'elapsed_time': 90.25}),
    ('integer_distance', {'distance_traveled': 10, 'elapsed_time': 3600}),
    ('tiny_distance', {'distance_traveled': 1e-05}),
    ('large_distance', {'distance_traveled': 1e21, 'elapsed_time': 1e6}),
  ]
  return [run_case(name, row, _validate) for name, row in rows]
