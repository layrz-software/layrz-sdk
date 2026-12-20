from typing import Any

from pydantic import BaseModel, ConfigDict, Field, ValidationError

from .command_definition import CommandDefinition
from .confiot_namespace import ConfIoTNamespace


class ConfIoTFile(BaseModel):
  """
  File that contains the configuration of some Layrz modules (a `.confiot` file).

  A missing namespace is `UNKNOWN` and a missing rev is `1`.
  """

  model_config = ConfigDict(
    validate_by_name=True,
    validate_by_alias=True,
    serialize_by_alias=True,
  )

  namespace: ConfIoTNamespace = Field(default=ConfIoTNamespace.UNKNOWN, description='Section of the file')
  rev: int = Field(default=1, description='Revision of the file')
  configuration: list[dict[str, Any]] | None = Field(default=None, description='Raw configuration of the file')

  @property
  def commands_configuration(self) -> list[CommandDefinition]:
    """
    Parses `configuration` as a list of `CommandDefinition`.

    Returns an empty list unless `namespace` is `COMMANDS`, and silently drops the entries that fail to
    validate, like the Dart SDK.
    """
    if self.namespace != ConfIoTNamespace.COMMANDS or self.configuration is None:
      return []

    commands: list[CommandDefinition] = []
    for entry in self.configuration:
      try:
        commands.append(CommandDefinition.model_validate(entry))
      except ValidationError:
        continue
    return commands
