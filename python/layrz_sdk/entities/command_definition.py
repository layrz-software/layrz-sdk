from pydantic import BaseModel, ConfigDict, Field

from .command_definition_source import CommandDefinitionSource
from .command_payload_definition import CommandPayloadDefinition


class CommandDefinition(BaseModel):
  """
  Describes a command that can be sent to a device.

  Unknown keys (for example the legacy `translationKey` of old `.confiot` files) are ignored when validating.

  Every key is always dumped (`None` becomes `null`) using the camelCase aliases, to match the `.confiot` files.
  """

  model_config = ConfigDict(
    validate_by_name=True,
    validate_by_alias=True,
    serialize_by_alias=True,
  )

  name: str = Field(description='Name of the command, also its translation key')
  description: str | None = Field(
    default=None,
    description='Fallback name of the command when the translation is not available',
  )
  sources: list[CommandDefinitionSource] = Field(description='Where the command comes from')
  payload: list[CommandPayloadDefinition] = Field(description='Parameters of the command')
