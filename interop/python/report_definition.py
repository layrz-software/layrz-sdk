"""Entry point of the report definition and the small builders shared by every page module."""

from typing import Any

from layrz_sdk.entities import Report, ReportCol, ReportHeader, ReportRow

REPORT_NAME = 'Layrz interop report'
"""Name of the report, shared by both languages."""


def h(content: Any, **kwargs: Any) -> ReportHeader:
  """
  Build a header.

  :param content: Header content
  :param kwargs: Extra `ReportHeader` fields
  :return: The header
  """
  return ReportHeader(content=content, **kwargs)


def c(content: Any, **kwargs: Any) -> ReportCol:
  """
  Build a data cell.

  :param content: Cell content
  :param kwargs: Extra `ReportCol` fields
  :return: The cell
  """
  return ReportCol(content=content, **kwargs)


def row(*cells: ReportCol, compact: bool = False) -> ReportRow:
  """
  Build a row.

  :param cells: Cells of the row
  :param compact: Compact flag
  :return: The row
  """
  return ReportRow(content=list(cells), compact=compact)


def build_report() -> Report:
  """
  Assemble the nine pages of the report, in order.

  :return: The report
  """
  # Imported here so the page modules can use the builders above without an import cycle
  from custom_page import custom_page
  from pages_data import compact_rows_page, data_types_page, grouped_headers_page
  from pages_features import (
    formulas_and_links_page,
    locked_page,
    naming_pages,
  )

  return Report(
    name=REPORT_NAME,
    pages=[
      data_types_page(),
      grouped_headers_page(),
      compact_rows_page(),
      formulas_and_links_page(),
      locked_page(),
      *naming_pages(),
      custom_page(),
    ],
  )
