"""Semantic dump of an XLSX workbook, in the schema documented in the parity README.

The dump is read back with openpyxl (cell values, styles, merges, hyperlinks, protection) and with the raw sheet
XML (column widths, row outline data, freeze panes), because openpyxl does not expose the latter faithfully.
"""

import zipfile
from collections.abc import Iterator
from contextlib import contextmanager
from pathlib import Path
from typing import Any
from xml.etree import ElementTree

from openpyxl import load_workbook
from openpyxl.cell.cell import Cell
from openpyxl.utils import get_column_letter
from openpyxl.worksheet.worksheet import Worksheet

_NS_MAIN = '{http://schemas.openxmlformats.org/spreadsheetml/2006/main}'
_NS_REL = '{http://schemas.openxmlformats.org/officeDocument/2006/relationships}'
_NS_PKG_REL = '{http://schemas.openxmlformats.org/package/2006/relationships}'


@contextmanager
def _keep_merged_cell_styles() -> Iterator[None]:
  """
  Stop openpyxl from replacing the cells covered by a merge with style-less placeholders.

  By default `Worksheet._clean_merge_range` drops every covered cell, which would hide the style that
  the exporter wrote on them. The patch is restored on exit.

  :return: Context manager iterator
  """
  original = Worksheet._clean_merge_range
  Worksheet._clean_merge_range = lambda self, mcr: None  # type: ignore[method-assign, assignment]
  try:
    yield
  finally:
    Worksheet._clean_merge_range = original  # type: ignore[method-assign]


def _number(value: float) -> float | int:
  """
  Normalise a number: integral values become `int` so the text is stable, everything else stays a float.

  :param value: Number read from the workbook
  :return: An `int` for integral values below 2**53, otherwise the float
  """
  if isinstance(value, float) and value.is_integer() and abs(value) < 2**53:
    return int(value)
  return value


def _color(color: Any) -> str | None:
  """
  Normalise an openpyxl colour to uppercase `RRGGBB`.

  :param color: openpyxl `Color` object or `None`
  :return: Uppercase `RRGGBB`, or `None` when the colour is not an explicit RGB value
  """
  rgb = getattr(color, 'rgb', None)
  if not isinstance(rgb, str):
    return None
  return rgb[-6:].upper()


def _border(cell: Cell) -> str:
  """
  Collapse the four borders of a cell into one word.

  :param cell: Cell to inspect
  :return: `thin` when all four sides are thin, `none` when no side has a border
  :raises ValueError: If only some sides have a border, which the schema cannot express
  """
  border = cell.border
  sides = [border.left.style, border.right.style, border.top.style, border.bottom.style]
  if all(side == 'thin' for side in sides):
    return 'thin'
  if not any(sides):
    return 'none'
  raise ValueError(f'Cell {cell.coordinate} has a border the schema cannot express: {sides}')


def _style(cell: Cell) -> dict[str, Any]:
  """
  Build the normalised style of a cell.

  :param cell: Cell to inspect
  :return: Style dictionary of the dump schema
  """
  fill = cell.fill
  size = cell.font.sz
  return {
    'font_name': cell.font.name,
    'font_size': _number(size) if size is not None else None,
    'bold': bool(cell.font.b),
    'font_color': _color(cell.font.color),
    'fill': _color(fill.fgColor) if fill.fill_type == 'solid' else None,
    'h_align': cell.alignment.horizontal,
    'v_align': cell.alignment.vertical,
    'border': _border(cell),
    'num_fmt': cell.number_format,
  }


def _hyperlink(cell: Cell) -> str | None:
  """
  Resolve the hyperlink of a cell as `target#anchor` (external) or the location (internal).

  :param cell: Cell to inspect
  :return: The normalised hyperlink, or `None` when the cell has none
  """
  link = cell.hyperlink
  if link is None:
    return None
  if link.target:
    return f'{link.target}#{link.location}' if link.location else link.target
  return link.location


def _cell(cell: Cell) -> dict[str, Any]:
  """
  Dump one cell. `value` is present for string/number/bool, `formula` and `array` only for formulas.

  :param cell: Cell to dump
  :return: Cell dictionary of the dump schema
  """
  value = cell.value
  out: dict[str, Any] = {}

  if value is None:
    out['type'] = 'blank'
  elif hasattr(value, 'ref') and hasattr(value, 'text'):
    out['type'] = 'formula'
    out['formula'] = str(value.text).removeprefix('{').removeprefix('=').removesuffix('}')
    out['array'] = True
  elif cell.data_type == 'f':
    out['type'] = 'formula'
    out['formula'] = str(value).removeprefix('=')
    out['array'] = False
  elif isinstance(value, bool):
    out['type'] = 'bool'
    out['value'] = value
  elif isinstance(value, int | float):
    out['type'] = 'number'
    out['value'] = _number(value)
  else:
    out['type'] = 'string'
    out['value'] = str(value)

  link = _hyperlink(cell)
  if link is not None:
    out['hyperlink'] = link
  out['style'] = _style(cell)
  return out


def _sheet_paths(archive: zipfile.ZipFile) -> dict[str, str]:
  """
  Map every sheet name to the path of its XML part, using workbook.xml and its relationships.

  :param archive: Opened XLSX archive
  :return: Mapping of sheet name to zip member path
  """
  rels = ElementTree.fromstring(archive.read('xl/_rels/workbook.xml.rels'))
  targets = {rel.get('Id', ''): rel.get('Target', '') for rel in rels.iter(f'{_NS_PKG_REL}Relationship')}
  workbook = ElementTree.fromstring(archive.read('xl/workbook.xml'))
  paths: dict[str, str] = {}
  for sheet in workbook.iter(f'{_NS_MAIN}sheet'):
    target = targets[sheet.get(f'{_NS_REL}id', '')]
    paths[sheet.get('name', '')] = target.lstrip('/') if target.startswith('/') else f'xl/{target}'
  return paths


def _raw_layout(xml: bytes) -> tuple[int, dict[str, float], dict[str, dict[str, Any]]]:
  """
  Read freeze rows, column widths and row outline data straight from the sheet XML.

  :param xml: Content of the sheet XML part
  :return: Tuple of freeze rows, column widths by letter and row options by 1-based row number
  """
  root = ElementTree.fromstring(xml)

  freeze_rows = 0
  pane = root.find(f'{_NS_MAIN}sheetViews/{_NS_MAIN}sheetView/{_NS_MAIN}pane')
  if pane is not None and pane.get('state') in ('frozen', 'frozenSplit'):
    freeze_rows = int(float(pane.get('ySplit', '0')))

  columns: dict[str, float] = {}
  for col in root.iter(f'{_NS_MAIN}col'):
    width = round(float(col.get('width', '0')), 6)
    for index in range(int(col.get('min', '1')), int(col.get('max', '1')) + 1):
      columns[get_column_letter(index)] = width

  rows: dict[str, dict[str, Any]] = {}
  for row in root.iter(f'{_NS_MAIN}row'):
    hidden = row.get('hidden') in ('1', 'true')
    level = int(row.get('outlineLevel', '0'))
    if hidden or level:
      rows[row.get('r', '')] = {'hidden': hidden, 'outline_level': level}

  return freeze_rows, columns, rows


def _column_order(letter: str) -> int:
  """
  Sort key of a column letter.

  :param letter: Column letters such as `A` or `AB`
  :return: 1-based column index
  """
  index = 0
  for char in letter:
    index = index * 26 + ord(char) - 64
  return index


def dump_xlsx(path: Path) -> dict[str, Any]:
  """
  Dump a workbook into the semantic schema compared by the Go parity tests.

  :param path: Path of an unencrypted XLSX file
  :return: Dictionary `{"sheets": [...]}`, deterministic for a given workbook content
  """
  with _keep_merged_cell_styles():
    book = load_workbook(path)

  sheets: list[dict[str, Any]] = []
  with zipfile.ZipFile(path) as archive:
    paths = _sheet_paths(archive)

    for ws in book.worksheets:
      freeze_rows, columns, rows = _raw_layout(archive.read(paths[ws.title]))

      cells: dict[str, Any] = {}
      for row in ws.iter_rows():
        for cell in row:
          if cell.value is None and not cell.has_style:
            continue
          cells[cell.coordinate] = _cell(cell)

      merges = sorted(
        (str(item) for item in ws.merged_cells.ranges),
        key=lambda ref: (ws[ref.split(':')[0]].row, ws[ref.split(':')[0]].column, ref),
      )

      sheets.append(
        {
          'name': ws.title,
          'freeze_rows': freeze_rows,
          'protected': bool(ws.protection.sheet),
          'merges': merges,
          'columns': dict(sorted(columns.items(), key=lambda item: _column_order(item[0]))),
          'rows': dict(sorted(rows.items(), key=lambda item: int(item[0]))),
          'cells': cells,
        }
      )

  return {'sheets': sheets}
