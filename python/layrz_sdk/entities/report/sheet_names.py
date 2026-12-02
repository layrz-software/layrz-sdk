"""Worksheet naming rules shared bit-for-bit with the Go port of the report engine"""

MAX_SHEET_NAME_UTF16_UNITS = 31
"""Maximum length of a worksheet name in Excel, counted in UTF-16 code units"""

_PAGE_NAME_MAX_CHARS = 20


def sanitize_sheet_name(page_name: str) -> str:
  """
  Clean a page name so it can be used as a worksheet name.

  The name is truncated to its first 20 code points, then every character that is not alphanumeric
  (`str.isalnum`), a space, `_` or `-` is removed.

  :param page_name: Raw name of the report page
  :return: Sanitized name, which can be empty
  """
  sheet_name = page_name[0:_PAGE_NAME_MAX_CHARS]

  # Allow only numbers, letters, spaces and _ or - characters
  # Other characters will be removed
  return ''.join(e for e in sheet_name if e.isalnum() or e in [' ', '_', '-'])


def _utf16_len(value: str) -> int:
  """
  Count the UTF-16 code units of a string.

  :param value: String to measure
  :return: Number of UTF-16 code units
  """
  return len(value.encode('utf-16-le')) // 2


def _fit(base: str, suffix: str) -> str:
  """
  Append a suffix to a name, dropping trailing code points of the name until the result fits in Excel's limit.

  :param base: Name to shorten when needed
  :param suffix: Suffix that is always kept intact (ASCII only)
  :return: `base + suffix` within `MAX_SHEET_NAME_UTF16_UNITS` UTF-16 code units
  """
  while base and _utf16_len(base) + len(suffix) > MAX_SHEET_NAME_UTF16_UNITS:
    base = base[:-1]

  return base + suffix


def unique_sheet_names(page_names: list[str]) -> list[str]:
  """
  Compute the worksheet name of every page, in order, guaranteeing that they are unique.

  For each page: the name is sanitized; an empty result becomes `Sheet<position>` (1-based position);
  while the candidate collides (case-insensitively, using `str.lower()`, no casefold) with a name already
  assigned, `_2`, `_3`, ... is appended, dropping trailing characters of the name so it fits in 31 UTF-16 units.

  :param page_names: Raw page names, in page order
  :return: Final worksheet names, one per page, in the same order
  """
  taken: set[str] = set()
  names: list[str] = []

  for index, page_name in enumerate(page_names):
    base = sanitize_sheet_name(page_name)
    if base == '':
      base = f'Sheet{index + 1}'

    candidate = _fit(base, '')
    counter = 2
    while candidate.lower() in taken:
      candidate = _fit(base, f'_{counter}')
      counter += 1

    taken.add(candidate.lower())
    names.append(candidate)

  return names
