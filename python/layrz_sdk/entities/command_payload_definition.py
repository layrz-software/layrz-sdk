from pydantic import BaseModel, ConfigDict, Field

from .command_payload_data_type import CommandPayloadDataType


class CommandPayloadDefinition(BaseModel):
  """
  Describes one parameter of a command payload.

  Every key is always dumped (`None` becomes `null`) using the camelCase aliases, to match the `.confiot` files.

  LIST convention: a parameter of type `LIST` carries an array of objects and the shape of every element is
  given by `nested`. `NESTED` carries a single object with the same shape.

  Regular expressions: `regex_pattern` is a full-match pattern written in the syntax shared by Go RE2, Dart and
  Python: no lookarounds and no backreferences.
  """

  model_config = ConfigDict(
    validate_by_name=True,
    validate_by_alias=True,
    serialize_by_alias=True,
  )

  parameter: str = Field(description='Name of the parameter, also its translation key')
  description: str | None = Field(
    default=None,
    description='Fallback name of the parameter when the translation is not available',
  )
  data_type: CommandPayloadDataType = Field(alias='dataType', description='Data type of the parameter')
  is_required: bool | None = Field(default=None, alias='isRequired', description='Whether the parameter is required')
  min_value: float | int | None = Field(
    default=None,
    alias='minValue',
    description='Minimum value. Only for INTEGER and FLOAT',
  )
  max_value: float | int | None = Field(
    default=None,
    alias='maxValue',
    description='Maximum value. Only for INTEGER and FLOAT',
  )
  min_length: int | None = Field(
    default=None,
    alias='minLength',
    description='Minimum length in characters. Only for STRING',
  )
  max_length: int | None = Field(
    default=None,
    alias='maxLength',
    description='Maximum length in characters. Only for STRING',
  )
  choices: list[str] | None = Field(default=None, description='List of choices. For CHOICE and CHOICE_INDEX')
  regex_pattern: str | None = Field(
    default=None,
    alias='regexPattern',
    description='Full-match regular expression, as a string. Only for STRING',
  )
  nested: list['CommandPayloadDefinition'] | None = Field(
    default=None,
    description='Describes the object (NESTED) or each element of the array (LIST)',
  )
  max_quantity: int | None = Field(
    default=None,
    alias='maxQuantity',
    description='Maximum number of items. Only for LIST and BLUETOOTH_PAIR',
  )
