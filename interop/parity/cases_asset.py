"""Asset and AssetMessage fixture cases."""

from __future__ import annotations

from typing import Any

from layrz_sdk.entities.asset import Asset
from layrz_sdk.entities.device import Device
from layrz_sdk.entities.telemetry import AssetMessage, DeviceMessage

from common import Json, run_case

FIXED_DEVICE: Json = {
  'id': 10,
  'name': 'Truck 1',
  'ident': 'abc',
  'protocol': 'proto',
  'protocol_id': 5,
  'model_id': 77,
  'modbus': None,
}

FIXED_PAYLOAD: Json = {
  'timestamp': 1700000000.123456,
  'position.latitude': 19.4326,
  'position.longitude': -99.1332,
  'position.speed': 42.5,
  'engine.on': True,
  'battery.voltage': 12.6,
  'ident': 'abc',
}


def asset_row(**overrides: Any) -> Json:
  """Build an asset row shaped like the service SELECT.

  Args:
    **overrides: Keys replacing the defaults.

  Returns:
    The row dict.
  """
  row: Json = {
    'id': 100,
    'name': 'Asset 1',
    'vin': 'VIN123',
    'plate': 'ABC-123',
    'kind_id': 4,
    'operation_mode': 'SINGLE',
    'primary_id': 10,
    'static_position': None,
    'points': [],
    'position': None,
    'owner_id': 1,
    'partition_number': 3,
  }
  row.update(overrides)
  return row


def _validate(row: Json) -> Json:
  """Validate an asset row and dump it by alias."""
  return Asset.model_validate(row).model_dump(mode='json', by_alias=True)


def _pts(*coords: tuple[float, float]) -> list[Json]:
  """Convert (lat, lon) tuples into point dicts."""
  return [{'latitude': lat, 'longitude': lon} for lat, lon in coords]


def build_asset() -> list[Json]:
  """Build all Asset cases.

  Returns:
    The list of fixture records.
  """
  rows: list[tuple[str, Json]] = []
  for mode in ('SINGLE', 'MULTIPLE', 'ASSETMULTIPLE', 'DISCONNECTED', 'STATIC', 'ZONE'):
    rows.append((f'mode_{mode}', asset_row(operation_mode=mode)))
  rows += [
    (
      'all_optional_null',
      asset_row(vin=None, plate=None, kind_id=None, primary_id=None, owner_id=None, partition_number=None),
    ),
    ('points_null', asset_row(points=None)),
    ('static_position_string', asset_row(operation_mode='STATIC', static_position='{"latitude": 1, "longitude": 2}')),
    ('static_position_no_altitude', asset_row(operation_mode='STATIC', static_position={'latitude': 19.4, 'longitude': -99.1})),
    (
      'static_position_with_altitude',
      asset_row(operation_mode='STATIC', static_position={'latitude': 19.4, 'longitude': -99.1, 'altitude': 2240.5}),
    ),
    ('static_position_invalid_dict', asset_row(operation_mode='STATIC', static_position={'latitude': 'x'})),
    ('lowercase_static_mode', asset_row(operation_mode='static')),
    ('unknown_mode', asset_row(operation_mode='WHATEVER')),
    ('operation_mode_null', asset_row(operation_mode=None)),
    ('zone_with_points', asset_row(operation_mode='ZONE', points=_pts((19.4, -99.1), (19.5, -99.2), (19.6, -99.0)))),
    ('points_with_altitude', asset_row(points=[{'latitude': 1.0, 'longitude': 2.0, 'altitude': 3.0}])),
    ('vin_int', asset_row(vin=123)),
    ('missing_optional_keys', {'id': 1, 'name': 'min', 'operation_mode': 'SINGLE'}),
  ]
  return [run_case(name, row, _validate) for name, row in rows]


def _parse(inp: Json) -> Json:
  """Run AssetMessage.parse_from_devicemessage on a recorded input and dump it."""
  device = Device.model_validate(inp['device'])
  dm = DeviceMessage.parse_from_dict(raw_payload=inp['device_message_payload'], device=device)
  asset = Asset.model_validate(inp['asset'])
  return AssetMessage.parse_from_devicemessage(device_message=dm, asset=asset).model_dump(mode='json', by_alias=True)


def build_asset_message() -> list[Json]:
  """Build all AssetMessage cases.

  Returns:
    The list of fixture records.
  """
  zone4 = _pts(
    (19.432608123456789, -99.133208987654321),
    (19.441234567891234, -99.145678912345678),
    (19.425987654321098, -99.150123456789012),
    (19.419876543210987, -99.121234567890123),
  )
  assets: list[tuple[str, Json]] = []
  for mode in ('SINGLE', 'MULTIPLE', 'ASSETMULTIPLE', 'DISCONNECTED'):
    assets.append((f'mode_{mode}', asset_row(operation_mode=mode)))
  assets += [
    ('STATIC_with_position', asset_row(operation_mode='STATIC', static_position={'latitude': 19.4, 'longitude': -99.1, 'altitude': 5.5})),
    ('STATIC_no_altitude', asset_row(operation_mode='STATIC', static_position={'latitude': 19.4, 'longitude': -99.1})),
    ('STATIC_null_static_position', asset_row(operation_mode='STATIC', static_position=None)),
    ('ZONE_0_points', asset_row(operation_mode='ZONE', points=[])),
    ('ZONE_1_point', asset_row(operation_mode='ZONE', points=_pts((19.4326, -99.1332)))),
    ('ZONE_2_points', asset_row(operation_mode='ZONE', points=_pts((10.0, 20.0), (20.0, 40.0)))),
    ('ZONE_3_points', asset_row(operation_mode='ZONE', points=_pts((0.0, 0.0), (0.0, 10.0), (10.0, 0.0)))),
    ('ZONE_4_nontrivial_points', asset_row(operation_mode='ZONE', points=zone4)),
    ('ZONE_collinear_points', asset_row(operation_mode='ZONE', points=_pts((1.0, 1.0), (2.0, 2.0), (3.0, 3.0)))),
  ]
  extra_payload: Json = dict(FIXED_PAYLOAD, **{'extra.key': 'v', 'nested': {'a': [1, 2]}})
  cases: list[Json] = []
  for name, row in assets:
    inp: Json = {'device_message_payload': FIXED_PAYLOAD, 'device': FIXED_DEVICE, 'asset': row}
    cases.append(run_case(name, inp, _parse))
  cases.append(
    run_case(
      'payload_prefixing_nested',
      {'device_message_payload': extra_payload, 'device': FIXED_DEVICE, 'asset': asset_row()},
      _parse,
    )
  )
  no_pos = {k: v for k, v in FIXED_PAYLOAD.items() if not k.startswith('position.')}
  cases.append(
    run_case(
      'single_without_position',
      {'device_message_payload': no_pos, 'device': FIXED_DEVICE, 'asset': asset_row()},
      _parse,
    )
  )
  return cases
