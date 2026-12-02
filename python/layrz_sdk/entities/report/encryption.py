"""In-memory encryption of `.xlsx` workbooks"""

from io import BytesIO

from msoffcrypto.format.ooxml import OOXMLFile

MAX_PASSWORD_UTF16_UNITS = 255
"""Maximum password length accepted by Microsoft Office, counted in UTF-16 code units"""


def validate_password(password: str) -> None:
  """
  Validate that a password can be used to protect a workbook.

  :param password: Password to validate
  :raises ValueError: If the password is longer than `MAX_PASSWORD_UTF16_UNITS` UTF-16 code units
  """
  units = len(password.encode('utf-16-le')) // 2
  if units > MAX_PASSWORD_UTF16_UNITS:
    raise ValueError(f'Password is too long: {units} UTF-16 units, the maximum is {MAX_PASSWORD_UTF16_UNITS}')


def encrypt_xlsx(data: bytes, password: str) -> bytes:
  """
  Encrypt an `.xlsx` workbook in memory (ECMA-376 Agile encryption, AES-256 / SHA-512).

  :param data: Plain `.xlsx` file content
  :param password: Password to open the workbook
  :return: Encrypted workbook content
  :raises ValueError: If the password is longer than `MAX_PASSWORD_UTF16_UNITS` UTF-16 code units
  """
  validate_password(password)

  output = BytesIO()
  OOXMLFile(BytesIO(data)).encrypt(password, output)
  return output.getvalue()
