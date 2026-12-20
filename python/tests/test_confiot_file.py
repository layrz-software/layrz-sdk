"""ConfIoT file, command definition and enum tests, driven by the fixture shared with the Go SDK"""

import json
from pathlib import Path

from layrz_sdk.entities import (
  CommandDefinition,
  CommandDefinitionSource,
  CommandPayloadDataType,
  CommandPayloadDefinition,
  ConfIoTFile,
  ConfIoTNamespace,
)

FIXTURE_PATH = Path(__file__).parents[2] / 'interop' / 'commands' / 'confiot_commands.json'


def test_round_trip_of_the_shared_file() -> None:
  raw = json.loads(FIXTURE_PATH.read_text())
  file = ConfIoTFile.model_validate(raw)

  assert file.namespace == ConfIoTNamespace.COMMANDS
  assert file.rev == 1
  assert file.model_dump(mode='json') == raw


def test_commands_configuration() -> None:
  file = ConfIoTFile.model_validate_json(FIXTURE_PATH.read_text())
  commands = file.commands_configuration

  assert [command.name for command in commands] == ['message_text', 'getinfo']
  assert commands[0].sources == [CommandDefinitionSource.LAYRZ_LINK]
  assert commands[0].payload[0].data_type == CommandPayloadDataType.INTEGER
  assert commands[0].payload[0].min_value == 5
  assert commands[1].sources == [CommandDefinitionSource.NATIVE]
  assert commands[1].payload[0].nested is not None

  dumped = commands[0].model_dump(mode='json')
  assert dumped['payload'][0]['minValue'] == 5.0
  assert isinstance(dumped['payload'][0]['minValue'], float)
  assert list(dumped) == ['name', 'description', 'sources', 'payload']
  assert dumped['payload'][0]['isRequired'] is None


def test_defaults_and_non_commands_namespace() -> None:
  file = ConfIoTFile.model_validate({})
  assert file.namespace == ConfIoTNamespace.UNKNOWN
  assert file.rev == 1
  assert file.configuration is None
  assert file.model_dump(mode='json') == {'namespace': 'UNKNOWN', 'rev': 1, 'configuration': None}
  assert file.commands_configuration == []

  config = ConfIoTFile(
    namespace=ConfIoTNamespace.CONFIG,
    configuration=[{'name': 'x', 'sources': [], 'payload': []}],
  )
  assert config.commands_configuration == []


def test_invalid_entries_are_dropped() -> None:
  file = ConfIoTFile.model_validate(
    {
      'namespace': 'COMMANDS',
      'rev': 2,
      'configuration': [
        {'name': 'ok', 'sources': ['BLE', 'FUTURE'], 'payload': []},
        {'sources': [], 'payload': []},
        {'name': 'no_payload', 'sources': []},
        {'name': 'bad_param', 'sources': [], 'payload': [{'description': 'no parameter'}]},
        {'name': 'bad_type', 'sources': [], 'payload': [{'parameter': 'p', 'dataType': None}]},
      ],
    }
  )

  commands = file.commands_configuration
  assert [command.name for command in commands] == ['ok']
  assert commands[0].sources == [CommandDefinitionSource.BLE, CommandDefinitionSource.CUSTOM]


def test_populate_by_name_and_alias() -> None:
  by_alias = CommandPayloadDefinition.model_validate({'parameter': 'p', 'dataType': 'FLOAT', 'isRequired': True})
  by_name = CommandPayloadDefinition(parameter='p', data_type=CommandPayloadDataType.FLOAT, is_required=True)
  assert by_alias == by_name
  assert CommandDefinition(name='n', sources=[], payload=[]).model_dump(mode='json') == {
    'name': 'n',
    'description': None,
    'sources': [],
    'payload': [],
  }


def test_enum_fallbacks() -> None:
  assert CommandDefinitionSource('SOMETHING_NEW') == CommandDefinitionSource.CUSTOM
  assert CommandPayloadDataType('nope') == CommandPayloadDataType.STRING
  assert ConfIoTNamespace('nope') == ConfIoTNamespace.UNKNOWN

  assert CommandDefinitionSource.NATIVE.value == 'NATIVE'
  assert [source.value for source in CommandDefinitionSource] == [
    'FLESPI',
    'CUSTOM',
    'LAYRZ_LINK',
    'BLE',
    'SERIAL',
    'PSG',
    'NATIVE',
  ]
  assert [data_type.value for data_type in CommandPayloadDataType] == [
    'STRING',
    'INTEGER',
    'FLOAT',
    'BOOLEAN',
    'CHOICE',
    'CHOICE_INDEX',
    'NESTED',
    'LIST',
    'BLUETOOTH_PAIR',
  ]


def test_legacy_translation_key_is_ignored() -> None:
  command = CommandDefinition.model_validate(
    {'name': 'n', 'description': None, 'sources': ['NATIVE'], 'payload': [], 'translationKey': None}
  )
  assert command.model_dump(mode='json') == {'name': 'n', 'description': None, 'sources': ['NATIVE'], 'payload': []}
  assert 'translationKey' not in command.model_dump(mode='json', by_alias=True)
