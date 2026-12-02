"""ModbusWait fixture cases (``ModbusWait.model_validate``)."""

from __future__ import annotations

from typing import Any

from layrz_sdk.entities.modbus import ModbusWait

from common import Json, run_case


def wait_row(**overrides: Any) -> Json:
  """Build a ModbusWait row.

  Args:
    **overrides: Keys replacing the defaults.

  Returns:
    The row dict.
  """
  row: Json = {
    'status': 'PENDING',
    'structure': 'SINGLE',
    'port_id': 1,
    'split_each': 2,
    'data_length': 4,
    'data_address': 16,
    'function_code': 3,
    'controller_address': 1,
  }
  row.update(overrides)
  return row


def _validate(row: Json) -> Json:
  """Validate a wait row and dump it by alias."""
  return ModbusWait.model_validate(row).model_dump(mode='json', by_alias=True)


def build() -> list[Json]:
  """Build all ModbusWait cases.

  Returns:
    The list of fixture records.
  """
  rows: list[tuple[str, Json]] = [
    ('ints', wait_row()),
    (
      'hex_strings',
      wait_row(data_length='1A', data_address='0x10', function_code='03', controller_address='FF', split_each='2'),
    ),
    ('split_each_numeric_string', wait_row(split_each='4')),
    ('split_each_abc', wait_row(split_each='abc')),
    ('split_each_null', wait_row(split_each=None)),
    ('split_each_float', wait_row(split_each=2.5)),
    ('split_each_bool', wait_row(split_each=True)),
    ('port_id_string', wait_row(port_id='3')),
    ('port_id_x', wait_row(port_id='x')),
    ('port_id_null', wait_row(port_id=None)),
    ('port_id_float', wait_row(port_id=3.0)),
    ('data_length_bad_hex', wait_row(data_length='xyz')),
    ('data_address_null', wait_row(data_address=None)),
    ('status_unknown', wait_row(status='NOPE')),
    ('structure_unknown', wait_row(structure='NOPE')),
  ]
  for status in ('PENDING', 'WAITING_FOR_SEND', 'SENT', 'ACK_RECEIVED', 'CANCELLED'):
    rows.append((f'status_{status}', wait_row(status=status)))
  for structure in ('SINGLE', 'MULTIPLE'):
    rows.append((f'structure_{structure}', wait_row(structure=structure)))
  return [run_case(name, row, _validate) for name, row in rows]
