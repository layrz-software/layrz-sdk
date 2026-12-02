"""Pages 1 to 3 of the report: data types, grouped headers and compact rows."""

from datetime import datetime, timezone

from report_definition import c, h, row

from layrz_sdk.entities import ReportDataType, ReportPage, ReportRow, TextAlignment

_DT = ReportDataType
_ALIGN = TextAlignment


def _utc(year: int, month: int, day: int, hour: int, minute: int, second: int) -> datetime:
  """
  Build a timezone-aware UTC datetime.

  :param year: Year
  :param month: Month
  :param day: Day
  :param hour: Hour
  :param minute: Minute
  :param second: Second
  :return: The aware datetime
  """
  return datetime(year, month, day, hour, minute, second, tzinfo=timezone.utc)


def data_types_page() -> ReportPage:
  """
  Page 1, one column per data type, with a styled last row.

  :return: The page
  """
  custom_format = '%d/%m/%Y %H:%M'
  names = ['Text', 'Integer', 'Float', 'Date', 'Date custom', 'Active', 'Amount']
  moments = [
    _utc(2026, 1, 15, 8, 30, 0),
    _utc(2026, 6, 30, 23, 59, 59),
    _utc(2026, 12, 1, 0, 0, 0),
  ]

  def plain(
    text: str, integer: int, number: float, moment: datetime, active: bool, amount: float, symbol: str
  ) -> ReportRow:
    """Build one unstyled row of the page."""
    return row(
      c(text),
      c(integer, data_type=_DT.INT),
      c(number, data_type=_DT.FLOAT),
      c(moment, data_type=_DT.DATETIME),
      c(moment, data_type=_DT.DATETIME, datetime_format=custom_format),
      c(active, data_type=_DT.BOOL),
      c(amount, data_type=_DT.CURRENCY, currency_symbol=symbol),
    )

  styled_moment = _utc(2026, 3, 9, 7, 5, 4)
  return ReportPage(
    name='Data types',
    freeze_header=True,
    headers=[h(name, bold=True, color='#1F4E78') for name in names],
    rows=[
      plain('Truck 01', 42, 12.5, moments[0], True, 1234.5, '$'),
      plain('Truck 02', 0, 0.125, moments[1], False, -250.75, '$'),
      plain('Excavator', -7, 1000.0, moments[2], True, 99.99, 'USD'),
      row(
        c('Styled', align=_ALIGN.CENTER, color='#FFF2CC'),
        c(5, data_type=_DT.INT, align=_ALIGN.RIGHT),
        c(3.14159, data_type=_DT.FLOAT, bold=True),
        c(styled_moment, data_type=_DT.DATETIME, color='#000000'),
        c(styled_moment, data_type=_DT.DATETIME, datetime_format=custom_format, color='#C00000'),
        c(False, data_type=_DT.BOOL, color='#E2EFDA'),
        c(10.0, data_type=_DT.CURRENCY, currency_symbol='$', align=_ALIGN.RIGHT, bold=True),
      ),
    ],
  )


def grouped_headers_page() -> ReportPage:
  """
  Page 2, a two-row grouped header built from `header_rows` only.

  :return: The page
  """

  def fuel_row(name: str, top: int, average: float, used: float, cost: float) -> ReportRow:
    """Build one data row of the page."""
    return row(
      c(name),
      c(top, data_type=_DT.INT),
      c(average, data_type=_DT.FLOAT),
      c(used, data_type=_DT.FLOAT),
      c(cost, data_type=_DT.CURRENCY, currency_symbol='$'),
    )

  return ReportPage(
    name='Grouped headers',
    freeze_header=True,
    header_rows=[
      [
        h('Asset', rowspan=2, bold=True),
        h('Speed', colspan=2, bold=True, color='#DDEBF7'),
        h('Fuel', colspan=2, bold=True, color='#FCE4D6'),
      ],
      [h('Max'), h('Avg'), h('Used'), h('Cost')],
    ],
    rows=[
      fuel_row('Truck 01', 88, 61.4, 120.5, 310.0),
      fuel_row('Truck 02', 95, 70.25, 98.0, 255.5),
      fuel_row('Excavator', 12, 6.5, 240.75, 640.0),
    ],
  )


def compact_rows_page() -> ReportPage:
  """
  Page 3, detail rows flagged compact followed by a bold total row per trip.

  :return: The page
  """

  def detail(trip: str, stop: str, minutes: int) -> ReportRow:
    """Build one compact detail row."""
    return row(c(trip), c(stop), c(minutes, data_type=_DT.INT), compact=True)

  def total(trip: str, minutes: int) -> ReportRow:
    """Build one bold total row."""
    return row(
      c(trip, bold=True),
      c('Total', bold=True),
      c(minutes, data_type=_DT.INT, bold=True),
    )

  return ReportPage(
    name='Compact rows',
    headers=[h('Trip', bold=True), h('Stop', bold=True), h('Minutes', bold=True)],
    rows=[
      detail('Trip A', 'Warehouse', 12),
      detail('Trip A', 'Port', 35),
      total('Trip A', 47),
      detail('Trip B', 'Depot', 8),
      detail('Trip B', 'Customer', 20),
      detail('Trip B', 'Workshop', 15),
      total('Trip B', 43),
    ],
  )
