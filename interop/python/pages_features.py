"""Pages 4 to 8 of the report: formulas and links, locked cell and the sheet naming probes."""

from report_definition import c, h, row

from layrz_sdk.entities import ReportDataType, ReportPage

_DT = ReportDataType


def formulas_and_links_page() -> ReportPage:
  """
  Page 4, a formula, a web link and a mail link next to plain numbers and text.

  :return: The page
  """
  return ReportPage(
    name='Formulas and links',
    headers=[h('Kind', bold=True), h('Value', bold=True)],
    rows=[
      row(c('Number a'), c(10, data_type=_DT.INT)),
      row(c('Number b'), c(32, data_type=_DT.INT)),
      row(c('Sum formula'), c('=SUM(B2:B3)')),
      row(c('Website'), c('https://layrz.com')),
      row(c('Mail'), c('mailto:support@layrz.com')),
      row(c('Plain text'), c('Not a formula')),
    ],
  )


def locked_page() -> ReportPage:
  """
  Page 5, one editable and one locked cell.

  :return: The page
  """
  return ReportPage(
    name='Locked',
    headers=[h('Field', bold=True), h('Value', bold=True)],
    rows=[
      row(c('Editable'), c('Change me')),
      row(c('Locked'), c('Protected', lock=True)),
    ],
  )


def _note_page(name: str, note: str) -> ReportPage:
  """
  Build a one-cell page used to probe the sheet naming rule.

  :param name: Page name
  :param note: Text of the only cell
  :return: The page
  """
  return ReportPage(name=name, headers=[h('Note', bold=True)], rows=[row(c(note))])


def naming_pages() -> list[ReportPage]:
  """
  Pages 6, 7 and 8, whose names collide, differ in case or need cleaning.

  :return: The three pages, in order
  """
  return [
    _note_page('Summary', 'First page named Summary'),
    _note_page('summary', 'Same name in lower case, renamed with a numeric suffix'),
    _note_page(
      'Fleet: weekly/monthly overview (2026)',
      'Long name with forbidden characters, cleaned and shortened',
    ),
  ]
