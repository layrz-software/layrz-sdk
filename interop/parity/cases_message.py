"""DeviceMessage fixture cases (``DeviceMessage.parse_from_dict`` and message-id handling)."""

from __future__ import annotations

from datetime import datetime
from typing import Any
from uuid import UUID

from layrz_sdk.constants import UTC
from layrz_sdk.entities.device import Device
from layrz_sdk.entities.telemetry import DeviceMessage
from layrz_sdk.helpers import compose_uuid

from common import Json, run_case

TS = 1700000000.123456
DEVICE: Json = {
  'id': 10,
  'name': 'Truck 1',
  'ident': 'abc',
  'protocol': 'proto',
  'protocol_id': 5,
  'model_id': 77,
  'modbus': None,
}


def full_payload(**overrides: Any) -> Json:
  """Build a full telemetry payload containing every rejected key.

  Args:
    **overrides: Keys replacing/adding to the defaults.

  Returns:
    The payload dict.
  """
  payload: Json = {
    'timestamp': TS,
    'ident': 'abc',
    'server.timestamp': 1700000001.5,
    'protocol.id': 5,
    'channel.id': 9,
    'device.name': 'Truck 1',
    'device.id': 10,
    'device.type.id': 3,
    'protocol_id': 5,
    'position.latitude': 19.4326,
    'position.longitude': -99.1332,
    'position.altitude': 2240,
    'position.speed': 42.5,
    'position.direction': 180,
    'position.satellites': 11,
    'position.hdop': 0.9,
    'engine.on': True,
    'battery.voltage': 12.6,
  }
  payload.update(overrides)
  return payload


def _record(dm: DeviceMessage) -> Json:
  """Build the output record for a parsed message."""
  return {
    'dump': dm.model_dump(mode='json', by_alias=True),
    'received_at': dm.received_at.timestamp(),
    'has_point': dm.has_point,
    'point_gis': dm.point_gis,
    'datum_gis': dm.datum_gis,
  }


def _parse(inp: Json) -> Json:
  """Parse ``inp['payload']`` with ``inp['device']`` and build the record."""
  device = Device.model_validate(inp['device'])
  return _record(DeviceMessage.parse_from_dict(raw_payload=inp['payload'], device=device))


def _pos(**coords: Any) -> Json:
  """Build a payload with only the given position coordinates."""
  payload: Json = {'timestamp': TS}
  payload.update({f'position.{k}': v for k, v in coords.items()})
  return payload


def _uuid7(ts: float) -> str:
  """Return a deterministic UUIDv7 string for ``ts``."""
  return str(compose_uuid(ts=datetime.fromtimestamp(ts, tz=UTC), bound='lower'))


def _message_id(inp: Json) -> Json:
  """Assign ``inp['pk']`` (string, or UUID when ``as_uuid``) to a parsed message and read received_at."""
  device = Device.model_validate(inp['device'])
  dm = DeviceMessage.parse_from_dict(raw_payload=inp['payload'], device=device)
  dm.pk = UUID(inp['pk']) if inp.get('as_uuid') else inp['pk']  # type: ignore[assignment]
  return {'received_at': dm.received_at.timestamp()}


def build() -> list[Json]:
  """Build all DeviceMessage cases.

  Returns:
    The list of fixture records.
  """
  payloads: list[tuple[str, Json, Json]] = [
    ('full_telemetry', full_payload(), DEVICE),
    ('timestamp_int', full_payload(timestamp=1700000000), DEVICE),
    ('timestamp_string', full_payload(timestamp='1700000000'), DEVICE),
    ('timestamp_ms', full_payload(timestamp=1700000000123), DEVICE),
    ('timestamp_bool_true', full_payload(timestamp=True), DEVICE),
    ('timestamp_null', full_payload(timestamp=None), DEVICE),
    ('timestamp_negative', full_payload(timestamp=-1.5), DEVICE),
    ('timestamp_zero', full_payload(timestamp=0), DEVICE),
    ('position_values_bool', _pos(latitude=True, longitude=False), DEVICE),
    ('position_only_latitude', _pos(latitude=19.4), DEVICE),
    ('position_only_longitude', _pos(longitude=-99.1), DEVICE),
    ('position_latitude_out_of_range', _pos(latitude=120, longitude=10), DEVICE),
    ('position_small_floats', _pos(latitude=1e-05, longitude=-1e-05), DEVICE),
    ('position_many_decimals', _pos(latitude=19.123456789012344, longitude=-99.123456789012344), DEVICE),
    ('position_int_coords', _pos(latitude=19, longitude=-99), DEVICE),
    ('position_zero_coords', _pos(latitude=0, longitude=0), DEVICE),
    ('position_large_float', _pos(latitude=1e21, longitude=1.5e-7), DEVICE),
    ('position_string_values_ignored', _pos(latitude='19.4', longitude='-99.1'), DEVICE),
    ('position_null_values_ignored', _pos(latitude=None, longitude=None), DEVICE),
    ('position_nested_key', {'timestamp': TS, 'position.a.b': 1.5}, DEVICE),
    ('device_protocol_id_zero', full_payload(), dict(DEVICE, protocol_id=0)),
    ('device_protocol_id_none', full_payload(), dict(DEVICE, protocol_id=None)),
    ('payload_nested_object', full_payload(**{'obj': {'a': 1, 'b': {'c': [1, 2, {'d': None}]}}}), DEVICE),
    ('payload_list_value', full_payload(**{'list': [1, 'two', 3.5, None, True]}), DEVICE),
    ('payload_unicode', full_payload(**{'name': 'Camión ñandú 日本語 \U0001f69a', 'ключ': 'значение'}), DEVICE),
    ('payload_numeric_variety', full_payload(big=9007199254740993, small=1e-07, neg=-0.0, f=1.0, e=1e21), DEVICE),
    ('payload_null_values', full_payload(a=None, b=''), DEVICE),
  ]
  cases = [run_case(n, {'payload': p, 'device': d}, _parse) for n, p, d in payloads]
  missing = {k: v for k, v in full_payload().items() if k != 'timestamp'}
  cases.append(run_case('timestamp_missing', {'payload': missing, 'device': DEVICE}, _parse, ['id', 'received_at']))
  return cases


def build_messageid() -> list[Json]:
  """Build the message-id cases (assigning ``pk`` after parse, then reading ``received_at``).

  Returns:
    The list of fixture records.
  """
  payload = full_payload()
  valid = _uuid7(1700000000.123)
  base: Json = {'payload': payload, 'device': DEVICE}
  inputs: list[tuple[str, Json]] = [
    ('valid_uuidv7_assigned_as_uuid', dict(base, pk=valid, as_uuid=True)),
    ('valid_uuidv7_assigned_as_string', dict(base, pk=valid)),
    ('invalid_string', dict(base, pk='not-a-uuid')),
    ('uuidv4_string', dict(base, pk='550e8400-e29b-41d4-a716-446655440000')),
    ('uuidv4_as_uuid', dict(base, pk='550e8400-e29b-41d4-a716-446655440000', as_uuid=True)),
    ('empty_string', dict(base, pk='')),
  ]
  return [run_case(f'messageid_{n}', i, _message_id) for n, i in inputs]
