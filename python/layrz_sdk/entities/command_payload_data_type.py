from enum import StrEnum
from typing import Any, Self


class CommandPayloadDataType(StrEnum):
  """
  Data type of a command payload parameter.

  Unknown values resolve to `STRING`, matching the Dart and Go SDKs.
  """

  STRING = 'STRING'
  """ Any text. Fallback for unknown values """

  INTEGER = 'INTEGER'
  """ A number without fractional part """

  FLOAT = 'FLOAT'
  """ Any number """

  BOOLEAN = 'BOOLEAN'
  """ A boolean value """

  CHOICE = 'CHOICE'
  """ One value of a list of string choices """

  CHOICE_INDEX = 'CHOICE_INDEX'
  """ A list of choices, but the payload carries the index of the choice instead of its value """

  NESTED = 'NESTED'
  """ A nested object described by the nested parameters """

  LIST = 'LIST'
  """ A list of objects, each one described by the nested parameters """

  BLUETOOTH_PAIR = 'BLUETOOTH_PAIR'
  """ A Bluetooth pairing: a MAC address, or a list of them """

  @classmethod
  def _missing_(cls, value: Any) -> 'CommandPayloadDataType | None':
    """Unknown strings fall back to `STRING`; other types (for example `None`) are rejected"""
    return cls.STRING if isinstance(value, str) else None

  def __str__(self: Self) -> str:
    """Readable property"""
    return self.name

  def __repr__(self: Self) -> str:
    """Readable property"""
    return f'CommandPayloadDataType.{self.name}'
