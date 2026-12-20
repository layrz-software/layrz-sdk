from enum import StrEnum
from typing import Any, Self


class ConfIoTNamespace(StrEnum):
  """
  Identifies which section of a ConfIoT file a configuration payload belongs to.

  Unknown values resolve to `UNKNOWN`, matching the Dart and Go SDKs.
  """

  COMMANDS = 'COMMANDS'
  """ The commands definition """

  CONFIG = 'CONFIG'
  """ The configuration definition """

  DEVICE_CONFIG = 'DEVICE_CONFIG'
  """ The device configuration definition, only handled by the official ConfIoT app """

  UNKNOWN = 'UNKNOWN'
  """ The file was edited wrong or the namespace is not defined. Fallback for unknown values """

  @classmethod
  def _missing_(cls, value: Any) -> 'ConfIoTNamespace | None':
    """Unknown strings fall back to `UNKNOWN`; other types (for example `None`) are rejected"""
    return cls.UNKNOWN if isinstance(value, str) else None

  def __str__(self: Self) -> str:
    """Readable property"""
    return self.name

  def __repr__(self: Self) -> str:
    """Readable property"""
    return f'ConfIoTNamespace.{self.name}'
