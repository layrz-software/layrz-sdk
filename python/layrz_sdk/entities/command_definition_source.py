from enum import StrEnum
from typing import Any, Self


class CommandDefinitionSource(StrEnum):
  """
  Command definition source: where a command definition comes from.

  Unknown values resolve to `CUSTOM`, matching the Dart and Go SDKs.
  """

  FLESPI = 'FLESPI'
  """ The command definition is based on the Flespi API """

  CUSTOM = 'CUSTOM'
  """ Custom command definition; it depends on the protocol and the server. Fallback for unknown values """

  LAYRZ_LINK = 'LAYRZ_LINK'
  """ The command definition is based on the Layrz Link Protocol v2 """

  BLE = 'BLE'
  """ The command definition is based on the Bluetooth Low Energy protocol """

  SERIAL = 'SERIAL'
  """ The command definition is based on the Serial protocol """

  PSG = 'PSG'
  """ The command definition is based on the PSG API """

  NATIVE = 'NATIVE'
  """ The command is in the device's native protocol, for example the Teltonika text commands """

  @classmethod
  def _missing_(cls, value: Any) -> 'CommandDefinitionSource | None':
    """Unknown strings fall back to `CUSTOM`; other types (for example `None`) are rejected"""
    return cls.CUSTOM if isinstance(value, str) else None

  def __str__(self: Self) -> str:
    """Readable property"""
    return self.name

  def __repr__(self: Self) -> str:
    """Readable property"""
    return f'CommandDefinitionSource.{self.name}'
