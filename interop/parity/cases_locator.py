"""Locator fixture cases (current repository Python SDK)."""

from __future__ import annotations

from typing import Any

from layrz_sdk.entities.locator import Locator

from cases_asset_current import rich_asset
from cases_trigger import FULL, trigger_row
from common import Json, run_case

LOCATOR_ID = '550e8400-e29b-41d4-a716-446655440000'


def locator_row(**overrides: Any) -> Json:
  """Build a minimal locator payload.

  Args:
    **overrides: Keys replacing or extending the defaults.

  Returns:
    The payload dict.
  """
  row: Json = {
    'id': LOCATOR_ID,
    'token': 'abc123def456',
    'owner_id': 7,
    'created_at': 1770465935.0,
    'updated_at': 1770465999.5,
    'mqtt_config': None,
  }
  row.update(overrides)
  return row


def _validate(row: Json) -> Json:
  """Validate a locator payload and dump it by alias."""
  return Locator.model_validate(row).model_dump(mode='json', by_alias=True)


GEOFENCE: Json = {
  'id': 10,
  'name': 'Zone A',
  'color': '#FF0000',
  'geom_wgs84': {'type': 'Polygon', 'coordinates': [[[0, 0], [0, 1], [1, 1], [0, 0]]]},
  'geom_web_mercator': {'type': 'Polygon', 'coordinates': [[[0, 0], [0, 111325.14], [111319.49, 111325.14], [0, 0]]]},
  'owner_id': 3,
}

MQTT: Json = {'host': 'mqtt.example.com', 'port': 8883, 'username': 'user', 'password': 'secret', 'topic': 'locators/abc'}


def build() -> list[Json]:
  """Build all Locator cases.

  Returns:
    The list of fixture records.
  """
  rows: list[tuple[str, Json]] = [
    ('minimal', locator_row()),
    ('mqtt_config_missing', {k: v for k, v in locator_row().items() if k != 'mqtt_config'}),
    ('mqtt_config_full', locator_row(mqtt_config=dict(MQTT))),
    ('mqtt_config_no_credentials', locator_row(mqtt_config={'host': 'h', 'port': 1883, 'topic': 't'})),
    ('mqtt_config_null_credentials', locator_row(mqtt_config={'host': 'h', 'port': 1883, 'username': None, 'password': None, 'topic': 't'})),
    (
      'with_expiry',
      locator_row(is_expired=True, expires_at=1770552335.25, customization_id=3),
    ),
    ('with_geofence', locator_row(geofences=[dict(GEOFENCE)])),
    ('geofence_without_owner', locator_row(geofences=[{k: v for k, v in GEOFENCE.items() if k != 'owner_id'}])),
    ('with_trigger', locator_row(triggers=[trigger_row(type='FORMULA', cooldown_time=60)])),
    ('with_full_trigger', locator_row(triggers=[dict(FULL)])),
    ('with_asset', locator_row(assets=[rich_asset()])),
    (
      'everything',
      locator_row(
        mqtt_config=dict(MQTT),
        assets=[rich_asset(), rich_asset(id=101, name='Second')],
        geofences=[dict(GEOFENCE)],
        triggers=[dict(FULL), trigger_row(id=2)],
        is_expired=False,
        expires_at=1770552335.0,
        customization_id=8,
      ),
    ),
    ('fractional_timestamps', locator_row(created_at=1770465935.123456, updated_at=1770465935.000001)),
    ('integer_timestamps', locator_row(created_at=1770465935, updated_at=1770465936)),
  ]
  return [run_case(name, row, _validate) for name, row in rows]
