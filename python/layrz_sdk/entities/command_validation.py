import math
import re
from dataclasses import dataclass
from typing import Any

from .command_definition import CommandDefinition
from .command_payload_data_type import CommandPayloadDataType
from .command_payload_definition import CommandPayloadDefinition

_MAC_ADDRESS = re.compile(r'(?:[0-9A-Fa-f]{2}(?::[0-9A-Fa-f]{2}){5}|[0-9A-Fa-f]{12})')
_MAC_MESSAGE = 'must be a MAC address (AA:BB:CC:DD:EE:FF or 12 hex digits)'


@dataclass(frozen=True)
class CommandViolation:
  """One rule broken by a payload."""

  path: str
  """ Locates the offending value, for example `params[1].id`. Top level parameters use their name """

  message: str
  """ Describes the broken rule. Messages are identical in the Go and Python SDKs """

  def __str__(self) -> str:
    """Formats the violation as `<path>: <message>`"""
    return f'{self.path}: {self.message}'


class CommandValidationError(ValueError):
  """Raised by `validate_payload`; carries every violation found in `violations`."""

  def __init__(self, violations: list[CommandViolation]) -> None:
    self.violations = violations
    super().__init__('invalid command payload: ' + '; '.join(str(violation) for violation in violations))


def validate_payload(definition: CommandDefinition, payload: dict[str, Any]) -> None:
  """
  Checks `payload` against the parameters of `definition`.

  Returns `None` when the payload is valid, otherwise raises `CommandValidationError` listing ALL the
  violations found, in definition order followed by unknown keys sorted by name. The Go SDK implements the same
  rules (`ValidatePayload`):

  - Keys that are not parameters of the definition are rejected (`unknown parameter`).
  - A parameter with `is_required` true must be present and not null. An absent or null optional parameter is
    skipped.
  - `STRING`: a string; `min_length`/`max_length` count characters; `regex_pattern` must match the whole string.
  - `INTEGER`: a number without fractional part (`3.0` is accepted, `3.5` is rejected); `min_value`/`max_value`
    bound it.
  - `FLOAT`: a number; `min_value`/`max_value` bound it.
  - `BOOLEAN`: a bool only.
  - `CHOICE`: a string that is one of `choices`.
  - `CHOICE_INDEX`: an integer that is a valid index of `choices`.
  - `NESTED`: an object validated against `nested`.
  - `LIST`: an array of objects, each validated against `nested`; at most `max_quantity` elements when set.
  - `BLUETOOTH_PAIR`: a MAC address (`AA:BB:CC:DD:EE:FF` or 12 hex digits), or an array of MAC addresses with at
    most `max_quantity` elements when set.

  Strings are never coerced to numbers, and booleans are not numbers. `regex_pattern` uses the syntax common to
  Go RE2, Dart and Python: lookarounds and backreferences are not supported, and an invalid pattern is reported
  as a violation.

  Paths use the parameter name, `[i]` for array elements and `.` for nested objects, for example `params[1].id`.

  Args:
    definition: The command definition to validate against.
    payload: The payload, as decoded from JSON.

  Raises:
    CommandValidationError: When the payload breaks at least one rule.
  """
  violations = _validate_object(definition.payload, payload, '')
  if violations:
    raise CommandValidationError(violations)


def _validate_object(
  params: list[CommandPayloadDefinition], obj: dict[str, Any], prefix: str
) -> list[CommandViolation]:
  """Validates `obj` against `params`, prefixing every path with `prefix`."""
  out: list[CommandViolation] = []
  known: set[str] = set()
  for param in params:
    known.add(param.parameter)
    path = f'{prefix}.{param.parameter}' if prefix else param.parameter

    value = obj.get(param.parameter)
    if value is None:
      if param.is_required:
        out.append(CommandViolation(path, 'is required'))
      continue
    out.extend(_validate_value(param, value, path))

  for key in sorted(key for key in obj if key not in known):
    out.append(CommandViolation(f'{prefix}.{key}' if prefix else key, 'unknown parameter'))
  return out


def _validate_value(param: CommandPayloadDefinition, value: Any, path: str) -> list[CommandViolation]:
  """Validates a non-null value against one parameter definition."""
  match param.data_type:
    case CommandPayloadDataType.INTEGER:
      return _validate_number(param, value, path, integral=True)
    case CommandPayloadDataType.FLOAT:
      return _validate_number(param, value, path, integral=False)
    case CommandPayloadDataType.BOOLEAN:
      return [] if isinstance(value, bool) else [CommandViolation(path, 'must be a boolean')]
    case CommandPayloadDataType.CHOICE:
      return _validate_choice(param, value, path)
    case CommandPayloadDataType.CHOICE_INDEX:
      return _validate_choice_index(param, value, path)
    case CommandPayloadDataType.NESTED:
      if not isinstance(value, dict):
        return [CommandViolation(path, 'must be an object')]
      return _validate_object(param.nested or [], value, path)
    case CommandPayloadDataType.LIST:
      return _validate_list(param, value, path)
    case CommandPayloadDataType.BLUETOOTH_PAIR:
      return _validate_bluetooth(param, value, path)
    case _:
      return _validate_string(param, value, path)


def _validate_string(param: CommandPayloadDefinition, value: Any, path: str) -> list[CommandViolation]:
  """Applies the STRING rules."""
  if not isinstance(value, str):
    return [CommandViolation(path, 'must be a string')]

  out: list[CommandViolation] = []
  if param.min_length is not None and len(value) < param.min_length:
    out.append(CommandViolation(path, f'must be at least {param.min_length} characters'))
  if param.max_length is not None and len(value) > param.max_length:
    out.append(CommandViolation(path, f'must be at most {param.max_length} characters'))
  if param.regex_pattern is not None:
    try:
      if re.fullmatch(param.regex_pattern, value) is None:
        out.append(CommandViolation(path, 'does not match the pattern'))
    except re.error:
      out.append(CommandViolation(path, 'has an invalid regex pattern'))
  return out


def _as_number(value: Any) -> float | int | None:
  """Returns `value` when it is a finite number (booleans are not numbers), otherwise `None`."""
  if isinstance(value, bool) or not isinstance(value, int | float):
    return None
  if isinstance(value, float) and not math.isfinite(value):
    return None
  return value


def _format_bound(value: float) -> str:
  """Renders a bound: integral values without fraction, the rest as `repr`."""
  number = float(value)
  if number.is_integer() and abs(number) < 1e15:
    return str(int(number))
  return repr(number)


def _validate_number(
  param: CommandPayloadDefinition,
  value: Any,
  path: str,
  *,
  integral: bool,
) -> list[CommandViolation]:
  """Applies the INTEGER (`integral` true) and FLOAT rules."""
  number = _as_number(value)
  if number is None or (integral and float(number) != math.trunc(number)):
    return [CommandViolation(path, 'must be an integer' if integral else 'must be a number')]

  out: list[CommandViolation] = []
  if param.min_value is not None and number < param.min_value:
    out.append(CommandViolation(path, f'must be at least {_format_bound(param.min_value)}'))
  if param.max_value is not None and number > param.max_value:
    out.append(CommandViolation(path, f'must be at most {_format_bound(param.max_value)}'))
  return out


def _validate_choice(param: CommandPayloadDefinition, value: Any, path: str) -> list[CommandViolation]:
  """Applies the CHOICE rules."""
  if not isinstance(value, str):
    return [CommandViolation(path, 'must be a string')]
  choices = param.choices or []
  if value in choices:
    return []
  return [CommandViolation(path, 'must be one of: ' + ', '.join(choices))]


def _validate_choice_index(param: CommandPayloadDefinition, value: Any, path: str) -> list[CommandViolation]:
  """Applies the CHOICE_INDEX rules."""
  number = _as_number(value)
  if number is None or float(number) != math.trunc(number):
    return [CommandViolation(path, 'must be an integer')]
  count = len(param.choices or [])
  if number < 0 or number >= count:
    return [CommandViolation(path, f'must be a valid choice index (0 to {count - 1})')]
  return []


def _validate_list(param: CommandPayloadDefinition, value: Any, path: str) -> list[CommandViolation]:
  """Applies the LIST rules."""
  if not isinstance(value, list):
    return [CommandViolation(path, 'must be an array')]

  out: list[CommandViolation] = []
  if param.max_quantity is not None and len(value) > param.max_quantity:
    out.append(CommandViolation(path, f'must contain at most {param.max_quantity} items'))
  for index, item in enumerate(value):
    if not isinstance(item, dict):
      out.append(CommandViolation(f'{path}[{index}]', 'must be an object'))
      continue
    out.extend(_validate_object(param.nested or [], item, f'{path}[{index}]'))
  return out


def _validate_bluetooth(param: CommandPayloadDefinition, value: Any, path: str) -> list[CommandViolation]:
  """Applies the BLUETOOTH_PAIR rules."""
  if isinstance(value, str):
    return [] if _MAC_ADDRESS.fullmatch(value) else [CommandViolation(path, _MAC_MESSAGE)]
  if not isinstance(value, list):
    return [CommandViolation(path, _MAC_MESSAGE)]

  out: list[CommandViolation] = []
  if param.max_quantity is not None and len(value) > param.max_quantity:
    out.append(CommandViolation(path, f'must contain at most {param.max_quantity} items'))
  for index, item in enumerate(value):
    if not isinstance(item, str) or not _MAC_ADDRESS.fullmatch(item):
      out.append(CommandViolation(f'{path}[{index}]', _MAC_MESSAGE))
  return out
