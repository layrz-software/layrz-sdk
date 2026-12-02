"""Page 9 of the report: a page written directly with the native xlsxwriter API."""

from typing import Any

from xlsxwriter.workbook import Workbook
from xlsxwriter.worksheet import Worksheet

from layrz_sdk.entities import CustomReportPage


def _build_sheet(*, sheet: Worksheet, workbook: Workbook, **kwargs: Any) -> None:
  """
  Write the cells of the custom page.

  :param sheet: Worksheet to fill
  :param workbook: Workbook that owns the sheet, needed to create the bold format
  :param kwargs: Unused extra arguments of the builder protocol
  """
  bold = workbook.add_format({'bold': True})

  sheet.merge_range('A1:C1', 'Custom page built with the native library', bold)

  sheet.write('A2', 'Item', bold)
  sheet.write('B2', 'Quantity', bold)
  sheet.write('C2', 'Unit price', bold)

  sheet.write('A3', 'Sensor')
  sheet.write_number('B3', 4)
  sheet.write_number('C3', 19.5)

  sheet.write('A4', 'Gateway')
  sheet.write_number('B4', 2)
  sheet.write_number('C4', 149)

  sheet.write('A5', 'Total units')
  sheet.write_formula('B5', '=SUM(B3:B4)')


def custom_page() -> CustomReportPage:
  """
  Page 9, the custom page.

  :return: The page
  """
  return CustomReportPage(name='Custom page', extended_builder=_build_sheet)
