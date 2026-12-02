"""Report definitions of every parity fixture case, built with the real Python models."""

from collections.abc import Callable
from datetime import datetime, timedelta, timezone
from typing import Any

from layrz_sdk.entities.report import (
  Report,
  ReportCol,
  ReportDataType,
  ReportHeader,
  ReportPage,
  ReportRow,
  TextAlignment,
)

_DT = ReportDataType
_ALIGN = TextAlignment

# Whitelisted strftime directives of the Go port (the strftime subset supported by both engines)
_DIRECTIVES = [
  '%Y',
  '%m',
  '%d',
  '%H',
  '%M',
  '%S',
  '%y',
  '%b',
  '%B',
  '%a',
  '%A',
  '%p',
  '%I',
  '%f',
  '%z',
  '%Z',
  '%j',
  '%%',
]


def _h(content: Any, **kwargs: Any) -> ReportHeader:
  """
  Build a header.

  :param content: Header content
  :param kwargs: Extra `ReportHeader` fields
  :return: The header
  """
  return ReportHeader(content=content, **kwargs)


def _c(content: Any, **kwargs: Any) -> ReportCol:
  """
  Build a data cell.

  :param content: Cell content
  :param kwargs: Extra `ReportCol` fields
  :return: The cell
  """
  return ReportCol(content=content, **kwargs)


def _row(*cells: ReportCol, compact: bool = False) -> ReportRow:
  """
  Build a row.

  :param cells: Cells of the row
  :param compact: Compact flag
  :return: The row
  """
  return ReportRow(content=list(cells), compact=compact)


def _flat_types() -> Report:
  """One flat page with every data type, alignments, colours and bold."""
  utc = timezone.utc
  headers = [
    _h('Name', color='#1565c0', bold=True, align=_ALIGN.LEFT),
    _h('Count'),
    _h('Ratio', color='#ffeb3b'),
    _h('Active', align=_ALIGN.RIGHT),
    _h('When', bold=True),
    _h('Price', color='#2e7d32'),
  ]
  rows = [
    _row(
      _c('Alpha', bold=True),
      _c(42, data_type=_DT.INT, align=_ALIGN.RIGHT),
      _c(3.14159, data_type=_DT.FLOAT, align=_ALIGN.CENTER),
      _c(True, data_type=_DT.BOOL),
      _c(datetime(2024, 1, 2, 3, 4, 5, tzinfo=utc), data_type=_DT.DATETIME),
      _c(1234.5, data_type=_DT.CURRENCY, currency_symbol='$', color='#e8f5e9'),
    ),
    _row(
      _c('Beta', color='#ffcdd2', align=_ALIGN.JUSTIFY),
      _c('17', data_type=_DT.INT),
      _c(2, data_type=_DT.FLOAT),
      _c(False, data_type=_DT.BOOL, bold=True),
      _c(
        datetime(2023, 12, 31, 23, 59, 58, tzinfo=timezone(timedelta(hours=-5))),
        data_type=_DT.DATETIME,
        datetime_format='%d/%m/%Y %H:%M',
      ),
      _c(-99.999, data_type=_DT.CURRENCY, currency_symbol='EUR'),
    ),
    _row(_c('Ünïcødé ñ 日本語'), _c(0, data_type=_DT.INT), _c(0, data_type=_DT.FLOAT), _c('', data_type=_DT.BOOL)),
  ]
  return Report(
    name='flat_types',
    pages=[ReportPage(name='Types', headers=headers, rows=rows), ReportPage(name='Second page', headers=[_h('Only')])],
  )


def _grouped_headers_freeze() -> Report:
  """Grouped headers (colspan and rowspan) with a frozen header block, plus a matrix-built page."""
  header_rows = [
    [
      _h('Asset', rowspan=2, color='#263238', bold=True),
      _h('Speed', colspan=2, color='#0277bd'),
      _h('Fuel', colspan=2, color='#ef6c00', align=_ALIGN.LEFT),
    ],
    [_h('Max'), _h('Avg'), _h('Used'), _h('Left')],
  ]
  rows = [
    _row(
      _c('Truck 1'), _c(98.5, data_type=_DT.FLOAT), _c(61, data_type=_DT.INT), _c(40.25, data_type=_DT.FLOAT), _c(12)
    ),
    _row(
      _c('Truck 2', bold=True),
      _c(80, data_type=_DT.INT),
      _c(55),
      _c(30.0, data_type=_DT.FLOAT),
      _c(9, data_type=_DT.INT),
    ),
  ]
  grouped = ReportPage(name='Grouped', header_rows=header_rows, rows=rows, freeze_header=True)
  three_levels = ReportPage.from_header_matrix(
    name='Three levels',
    headers=[['Asset'], ['Telemetry', 'Speed', 'Max'], ['Telemetry', 'Speed', 'Avg'], ['Telemetry', 'Fuel']],
    rows=[_row(_c('A'), _c(1, data_type=_DT.INT), _c(2, data_type=_DT.INT), _c(3, data_type=_DT.INT))],
    freeze_header=True,
  )
  return Report(name='grouped_headers_freeze', pages=[grouped, three_levels])


def _no_headers() -> Report:
  """Pages without headers: the first sheet row stays blank, with and without a freeze."""
  rows = [_row(_c('first'), _c(1, data_type=_DT.INT)), _row(_c('second'), _c(2.5, data_type=_DT.FLOAT))]
  return Report(
    name='no_headers',
    pages=[
      ReportPage(name='Plain', rows=rows),
      ReportPage(name='Frozen', rows=rows, freeze_header=True),
      ReportPage(name='Nothing'),
    ],
  )


def _compact_rows() -> Report:
  """Rows mixing compact and regular, compact rows at the start, middle and end."""
  rows = [
    _row(_c('compact first'), compact=True),
    _row(_c('regular'), _c(1, data_type=_DT.INT)),
    _row(_c('compact a'), compact=True),
    _row(_c('compact b'), compact=True),
    _row(_c('regular 2'), _c(2, data_type=_DT.INT)),
    _row(_c('compact last'), compact=True),
  ]
  return Report(name='compact_rows', pages=[ReportPage(name='Compact', headers=[_h('Text'), _h('N')], rows=rows)])


def _locked_cell() -> Report:
  """One locked cell protects the whole first sheet, the second sheet has none."""
  locked = ReportPage(
    name='Locked',
    headers=[_h('A'), _h('B')],
    rows=[_row(_c('free'), _c('mine', lock=True)), _row(_c('free 2'), _c('free 3'))],
  )
  free = ReportPage(name='Unlocked', headers=[_h('A')], rows=[_row(_c('x', lock=False))])
  return Report(name='locked_cell', pages=[locked, free])


def _formulas_and_urls() -> Report:
  """STR tokens that xlsxwriter turns into formulas, array formulas, hyperlinks or plain strings."""
  tokens = [
    '=1+1',
    '{=SUM(A1:A2)}',
    '=STDEV.S(A1:A2)',
    'http://x.com/a b',
    'https://x.com/p#frag',
    'mailto:a@b.c',
    'internal:Sheet1!A1',
    'ftp://f.org',
    'HTTP://upper.com',
    'http://x.com/' + 'a' * 2087,
    '',
  ]
  tokens_page = ReportPage(name='Tokens', headers=[_h('Token')], rows=[_row(_c(token)) for token in tokens])
  header_tokens = ReportPage(
    name='Header tokens',
    headers=[_h('=2+2'), _h('http://h.com'), _h(42), _h(1.5), _h(True), _h(None), _h(''), _h('{=SUM(1,2)}')],
    rows=[_row(*[_c('v') for _ in range(8)])],
  )
  return Report(name='formulas_and_urls', pages=[tokens_page, header_tokens])


def _conversions() -> Report:
  """Per data type conversions, including the failure fallbacks and every whitelisted strftime directive."""
  plus2 = timezone(timedelta(hours=2))
  stamp = datetime(2024, 3, 9, 7, 5, 4, 123456, tzinfo=plus2)
  rows: list[ReportRow] = []

  for value in ['1.5', 1.9, '7', ' +1_000 ']:
    rows.append(_row(_c(value, data_type=_DT.INT)))
  for value in ['abc', 3, '1e3']:
    rows.append(_row(_c(value, data_type=_DT.FLOAT)))
  for value in [0, '', 'false']:
    rows.append(_row(_c(value, data_type=_DT.BOOL)))
  for value in [None, True, 0.30000000000000004, 1.0, 1e16, 1e-05]:
    rows.append(_row(_c(value, data_type=_DT.STR)))
  rows.append(_row(_c(1234.5, data_type=_DT.CURRENCY, currency_symbol='$')))
  rows.append(_row(_c(stamp, data_type=_DT.DATETIME)))
  rows.append(
    _row(
      _c(datetime(1999, 12, 31, 23, 0, 0, tzinfo=timezone(timedelta(hours=-5, minutes=-30))), data_type=_DT.DATETIME)
    )
  )
  rows.append(
    _row(_c(datetime(2000, 1, 1, 0, 0, 0, tzinfo=timezone.utc), data_type=_DT.DATETIME, datetime_format='%A %d %B %Y'))
  )
  for directive in _DIRECTIVES:
    rows.append(_row(_c(stamp, data_type=_DT.DATETIME, datetime_format=f'[{directive}]')))
  rows.append(_row(_c(stamp, data_type=_DT.DATETIME, datetime_format=' '.join(_DIRECTIVES))))

  return Report(name='conversions', pages=[ReportPage(name='Conversions', headers=[_h('Value')], rows=rows)])


def _sheet_names(case: str, names: list[str]) -> Callable[[], Report]:
  """
  Build a factory of a report whose pages carry the given names.

  :param case: Report name
  :param names: Page names, in order
  :return: Zero-argument factory of the report
  """

  def factory() -> Report:
    pages = [ReportPage(name=name, headers=[_h('H')], rows=[_row(_c(f'p{i}'))]) for i, name in enumerate(names, 1)]
    return Report(name=case, pages=pages)

  return factory


def _zero_pages() -> Report:
  """A report without pages: xlsxwriter writes one empty default sheet."""
  return Report(name='zero_pages', pages=[])


def _dark_colors() -> Report:
  """Dark, light and boundary colours, in mixed case, to exercise the black/white text colour rule."""
  colors = [
    '#000000',
    '#1A1A2E',
    '#333333',
    '#7f7f7f',
    '#808080',
    '#ffffff',
    '#FF0000',
    '#00ff00',
    '#0000ff',
    '#ffff00',
    '#AbCdEf',
  ]
  headers = [_h(color, color=color, bold=index % 2 == 0) for index, color in enumerate(colors)]
  rows = [
    _row(*[_c(f'cell {color}', color=color) for color in colors]),
    _row(*[_c(index, color=color, data_type=_DT.INT, align=_ALIGN.RIGHT) for index, color in enumerate(colors)]),
  ]
  return Report(name='dark_colors', pages=[ReportPage(name='Dark', headers=headers, rows=rows)])


def _wide_and_empty() -> Report:
  """A column wider than 255, a column holding only empty strings, an empty row and a short header."""
  rows = [
    _row(_c('w' * 300), _c(''), _c('x')),
    _row(),
    _row(_c('short'), _c(''), _c('')),
  ]
  page = ReportPage(name='Wide', headers=[_h('Wide'), _h('Empty'), _h('X' * 120)], rows=rows)
  only_empty = ReportPage(name='Only empty', rows=[_row(_c(''), _c(''))])
  return Report(name='wide_and_empty', pages=[page, only_empty])


SHEET_NAME_EXAMPLES: dict[str, list[str]] = {
  'sheet_names_e01': ['Trips', 'Trips'],
  'sheet_names_e02': ['Trips', 'trips', 'TRIPS'],
  'sheet_names_e03': ['A', 'A', 'A_2'],
  'sheet_names_e04': ['***', 'Sheet1'],
  'sheet_names_e05': ['Ventas: Q1', 'Ventas Q1'],
  'sheet_names_e06': ['Resumen mensual 2024 enero', 'Resumen mensual 2024 febrero'],
  'sheet_names_e07': ['\U00020000' * 20, '\U00020000' * 20],
  'sheet_names_e08': ['İ', 'i'],
  'sheet_names_e09': ['Straße', 'STRASSE'],
  'sheet_names_e10': ['Página ñ #1: abcdefghijklmnopqrstuv'],
}
"""Worked examples E1 to E10 of the shared sheet-naming rule, one report each (their names would collide)"""

CASES: dict[str, Callable[[], Report]] = {
  'flat_types': _flat_types,
  'grouped_headers_freeze': _grouped_headers_freeze,
  'no_headers': _no_headers,
  'compact_rows': _compact_rows,
  'locked_cell': _locked_cell,
  'formulas_and_urls': _formulas_and_urls,
  'conversions': _conversions,
  **{case: _sheet_names(case, names) for case, names in SHEET_NAME_EXAMPLES.items()},
  'zero_pages': _zero_pages,
  'dark_colors': _dark_colors,
  'wide_and_empty': _wide_and_empty,
}
"""Every case, by fixture file prefix"""
