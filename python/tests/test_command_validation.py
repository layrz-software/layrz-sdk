"""Command payload validator tests, driven by the fixture shared with the Go SDK"""

import json
from pathlib import Path
from typing import Any

import pytest

from layrz_sdk.entities import (
  CommandDefinition,
  CommandPayloadDataType,
  CommandPayloadDefinition,
  CommandValidationError,
  validate_payload,
)

FIXTURE = json.loads((Path(__file__).parents[2] / 'interop' / 'commands' / 'validation_cases.json').read_text())
DEFINITION = CommandDefinition.model_validate(FIXTURE['definition'])


def test_shared_table_is_loaded() -> None:
  assert len(FIXTURE['cases']) >= 40


@pytest.mark.parametrize('case', FIXTURE['cases'], ids=[case['name'] for case in FIXTURE['cases']])
def test_validate_payload_shared_cases(case: dict[str, Any]) -> None:
  expected = [(item['path'], item['message']) for item in case['violations']]

  if not expected:
    validate_payload(DEFINITION, case['payload'])
    return

  with pytest.raises(CommandValidationError) as raised:
    validate_payload(DEFINITION, case['payload'])
  assert [(item.path, item.message) for item in raised.value.violations] == expected


def test_error_message_lists_every_violation() -> None:
  with pytest.raises(CommandValidationError) as raised:
    validate_payload(DEFINITION, {'zeta': 1})
  assert str(raised.value) == 'invalid command payload: name: is required; zeta: unknown parameter'
  assert isinstance(raised.value, ValueError)


def test_invalid_regex_is_a_violation() -> None:
  definition = CommandDefinition(
    name='x',
    sources=[],
    payload=[CommandPayloadDefinition(parameter='s', data_type=CommandPayloadDataType.STRING, regex_pattern='(')],
  )
  with pytest.raises(CommandValidationError) as raised:
    validate_payload(definition, {'s': 'a'})
  assert [(item.path, item.message) for item in raised.value.violations] == [('s', 'has an invalid regex pattern')]


def test_non_finite_numbers_are_rejected() -> None:
  definition = CommandDefinition(
    name='x',
    sources=[],
    payload=[CommandPayloadDefinition(parameter='n', data_type=CommandPayloadDataType.FLOAT)],
  )
  for value in (float('nan'), float('inf')):
    with pytest.raises(CommandValidationError):
      validate_payload(definition, {'n': value})
