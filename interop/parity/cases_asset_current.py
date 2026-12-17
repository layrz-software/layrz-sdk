"""Asset fixture cases with nested entities (current repository Python SDK)."""

from __future__ import annotations

from typing import Any

from layrz_sdk.entities.asset import Asset

from common import Json, run_case

DEVICE: Json = {
  'id': 10,
  'name': 'Truck 1',
  'ident': 'abc',
  'protocol': 'proto',
  'protocol_id': 5,
  'is_primary': True,
  'modbus': None,
}

SENSOR: Json = {
  'id': 15,
  'name': 'Temperature',
  'slug': 'temperature',
  'type': 'LAMBDA',
  'subtype': 'CONDITION',
  'formula': "GET_PARAM('temp') * 0.1",
  'script': '',
  'mask': [
    {'icon': 'thermometer-high', 'text': 'Hot', 'color': '#FF0000', 'value': 40},
    {'icon': None, 'text': None, 'color': None, 'value': '12.5'},
    {'value': 'abc'},
    {},
  ],
  'measuring_unit': '°C',
  'has_validator': True,
  'min_value': -40,
  'max_value': 125.5,
  'is_instant': True,
  'ranges': [{'x': 0, 'y': 10.5}],
  'has_headers': True,
  'headers': ['a', 'b'],
  'csv_separator': ';',
  'parameter': 'temp',
  'parent_id': 3,
  'function_id': 4,
  'is_legacy': True,
  'max_history_search': 300.5,
}


def rich_asset(**overrides: Any) -> Json:
  """Build an asset payload with every nested entity populated.

  Args:
    **overrides: Keys replacing the defaults.

  Returns:
    The payload dict.
  """
  row: Json = {
    'id': 100,
    'name': 'Asset 1',
    'vin': 'VIN123',
    'plate': 'ABC-123',
    'kind_id': 4,
    'operation_mode': 'SINGLE',
    'sensors': [dict(SENSOR), {'id': 16, 'name': 'Min', 'slug': 'min'}],
    'custom_fields': [{'id': 5, 'name': 'cf', 'value': 'v', 'is_fixed': True}, {'name': 'cf2', 'value': 'v2'}],
    'devices': [dict(DEVICE)],
    'primary_id': 10,
    'contacts': [{'name': 'Ann', 'phone': '+5215555555555', 'email': 'ann@example.com'}, {}],
    'owner_id': 1,
    'partition_number': 3,
    'authenticated_users': [{'id': 1, 'name': 'Root'}],
    'authenticated_assets': [{'id': 2, 'name': 'Other'}],
  }
  row.update(overrides)
  return row


def _validate(row: Json) -> Json:
  """Validate an asset payload and dump it by alias."""
  return Asset.model_validate(row).model_dump(mode='json', by_alias=True)


def build() -> list[Json]:
  """Build all nested-entity Asset cases.

  Returns:
    The list of fixture records.
  """
  rows: list[tuple[str, Json]] = [
    ('rich_single', rich_asset()),
    ('rich_multiple_modes_assetmultiple', rich_asset(operation_mode='ASSETMULTIPLE', children=[rich_asset(id=101, name='Child')])),
    ('children_dropped_when_single', rich_asset(children=[rich_asset(id=101)])),
    ('no_auth_lists', {k: v for k, v in rich_asset().items() if not k.startswith('authenticated_')}),
    ('sensor_minimal', rich_asset(sensors=[{'id': 1, 'name': 's', 'slug': 's'}])),
    ('sensor_mask_null', rich_asset(sensors=[{'id': 1, 'name': 's', 'slug': 's', 'mask': None}])),
    ('sensor_zero_history', rich_asset(sensors=[{'id': 1, 'name': 's', 'slug': 's', 'max_history_search': 0}])),
    ('sensor_unknown_type', rich_asset(sensors=[{'id': 1, 'name': 's', 'slug': 's', 'type': 'UNKNOWN', 'subtype': 'UNKNOWN'}])),
    ('device_with_model', rich_asset(devices=[dict(DEVICE, model='MST01')])),
    ('static_with_position', rich_asset(operation_mode='STATIC', devices=[], static_position={'latitude': 19.4, 'longitude': -99.1, 'altitude': 5.5})),
  ]
  return [run_case(name, row, _validate) for name, row in rows]
