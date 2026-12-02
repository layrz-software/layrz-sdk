"""Device fixture cases (``Device.model_validate`` on service-shaped rows)."""

from __future__ import annotations

from typing import Any

from layrz_sdk.entities.device import Device

from common import Json, run_case


def modbus_param(**overrides: Any) -> Json:
  """Build a realistic modbus parameter dict.

  Args:
    **overrides: Keys replacing the defaults.

  Returns:
    The parameter dict.
  """
  base: Json = {
    'schema': 'SINGLE',
    'split_each': 2,
    'data_length': 4,
    'data_address': 16,
    'function_code': 3,
    'controller_address': 1,
  }
  base.update(overrides)
  return base


def device_row(**overrides: Any) -> Json:
  """Build a device row shaped like the service SELECT.

  Args:
    **overrides: Keys replacing the defaults.

  Returns:
    The row dict (keys id,name,ident,protocol,protocol_id,model_id,modbus).
  """
  row: Json = {
    'id': 10,
    'name': 'Truck 1',
    'ident': 'abc',
    'protocol': 'proto',
    'protocol_id': 5,
    'model_id': 77,
    'modbus': None,
  }
  row.update(overrides)
  return row


def _validate(row: Json) -> Json:
  """Validate a device row and dump it by alias."""
  return Device.model_validate(row).model_dump(mode='json', by_alias=True)


def build() -> list[Json]:
  """Build all device cases.

  Returns:
    The list of fixture records.
  """
  hexp = modbus_param(
    schema='MULTIPLE',
    split_each='2',
    data_length='1A',
    data_address='0x10',
    function_code='03',
    controller_address='0x0A',
  )
  without_primary = device_row()
  rows: list[tuple[str, Json]] = [
    ('normal_no_modbus_key', {k: v for k, v in device_row().items() if k != 'modbus'}),
    ('modbus_null', device_row(modbus=None)),
    (
      'modbus_valid_ints',
      device_row(modbus={'port_id': 'COM1', 'is_enabled': True, 'parameters': [modbus_param(), modbus_param(data_address=32)]}),
    ),
    ('modbus_hex_strings', device_row(modbus={'port_id': 'COM1', 'is_enabled': True, 'parameters': [hexp]})),
    ('modbus_missing_port_id', device_row(modbus={'is_enabled': True, 'parameters': [modbus_param()]})),
    ('modbus_port_id_int', device_row(modbus={'port_id': 3, 'is_enabled': True, 'parameters': []})),
    ('modbus_missing_is_enabled_and_parameters', device_row(modbus={'port_id': 'p'})),
    ('modbus_bad_hex', device_row(modbus={'port_id': 'p', 'parameters': [modbus_param(data_length='zz')]})),
    ('modbus_float_split_each', device_row(modbus={'port_id': 'p', 'parameters': [modbus_param(split_each=2.5)]})),
    ('protocol_null', device_row(protocol=None)),
    ('protocol_id_null', device_row(protocol_id=None)),
    ('is_primary_missing', without_primary),
    ('is_primary_true', device_row(is_primary=True)),
    ('is_primary_string_yes', device_row(is_primary='Yes')),
    ('is_primary_int_1', device_row(is_primary=1)),
    ('id_string', device_row(id='10')),
    ('model_id_ignored_extra_key', device_row(model_id=None)),
  ]
  return [run_case(name, row, _validate) for name, row in rows]
