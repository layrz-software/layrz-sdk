import logging
import os
import time
import warnings
from io import BytesIO
from pathlib import Path
from typing import Any, Literal, Optional, Self, overload

import xlsxwriter
from pathvalidate import sanitize_filename
from pydantic import BaseModel, ConfigDict, Field, field_validator

from layrz_sdk.helpers.color import use_black

from .custom_report_page import CustomReportPage
from .encryption import encrypt_xlsx, validate_password
from .header_layout import layout_header_grid, leaf_headers
from .report_data_type import ReportDataType
from .report_format import ReportFormat
from .report_page import ReportPage
from .sheet_names import unique_sheet_names

log = logging.getLogger(__name__)
DEFAULT_FONT = 'Calibri'
XLSX_AUTHOR = 'Layrz'
"""Author and last editor recorded in the document properties of every workbook, as the Go engine does"""


class Report(BaseModel):
  """Report definition"""

  model_config = ConfigDict(
    validate_by_name=False,
    validate_by_alias=True,
    serialize_by_alias=True,
  )

  name: str = Field(description='Name of the report. Length should be less than 60 characters')
  pages: list[ReportPage | CustomReportPage] = Field(
    description='List of report pages',
    default_factory=list,
  )
  export_format: Optional[ReportFormat] = Field(description='Export format of the report', default=None)

  @field_validator('export_format', mode='before')
  def _validate_export_format(cls: 'Report', value: Any) -> Any:
    if value is not None:
      warnings.warn(
        'export_format is deprecated, use the export method instead',
        DeprecationWarning,
        stacklevel=2,
      )

    return value

  @property
  def filename(self: Self) -> str:
    """Report filename"""
    return f'{sanitize_filename(self.name)}_{int(time.time() * 1000)}.xlsx'

  @overload
  def export(
    self: Self,
    path: Path | str,
    export_format: Literal[ReportFormat.MICROSOFT_EXCEL] = ReportFormat.MICROSOFT_EXCEL,
    password: str | None = None,
    msoffice_crypt_path: str | None = None,
  ) -> Path: ...

  @overload
  def export(
    self: Self,
    path: Path | str,
    export_format: Literal[ReportFormat.JSON] = ReportFormat.JSON,
    password: str | None = None,
    msoffice_crypt_path: str | None = None,
  ) -> dict[str, Any]: ...

  def export(
    self: Self,
    path: Path | str,
    export_format: ReportFormat | None = None,
    password: str | None = None,
    msoffice_crypt_path: str | None = None,
  ) -> Path | dict[str, Any]:
    """
    Export report to file

    :param path: Path or string to save the report
    :param export_format: Format to export the report
    :param password: Password to protect the file (Only works with Microsoft Excel format)
    :param msoffice_crypt_path: Deprecated and ignored, files are encrypted in memory. Kept for backwards compatibility
    :return: Full path of the exported file or JSON representation of the report

    :raises AttributeError: If the export format is not supported
    :raises ValueError: If the password is longer than 255 UTF-16 units (Microsoft Excel format only)
    """
    if export_format:
      if export_format == ReportFormat.MICROSOFT_EXCEL:
        return self._export_xlsx(path=path, password=password, msoffice_crypt_path=msoffice_crypt_path)
      elif export_format == ReportFormat.JSON:
        if password:
          return {'name': self.name, 'is_protected': True, 'pages': []}
        return self._export_json()
      else:
        raise AttributeError(f'Unsupported export format: {export_format}')

    if self.export_format == ReportFormat.MICROSOFT_EXCEL:
      return self._export_xlsx(path=path, password=password, msoffice_crypt_path=msoffice_crypt_path)
    elif self.export_format == ReportFormat.JSON:
      if password:
        return {'name': self.name, 'is_protected': True, 'pages': []}
      return self._export_json()
    else:
      raise AttributeError(f'Unsupported export format: {self.export_format}')

  @warnings.deprecated('export_as_json is deprecated, use export with export_format=ReportFormat.JSON instead')
  def export_as_json(self: Self) -> dict[str, Any]:
    """Returns the report as a JSON dict"""
    return self._export_json()

  def _export_json(self: Self) -> dict[str, Any]:
    """Returns a JSON dict of the report"""
    json_pages = []
    for page in self.pages:
      if isinstance(page, CustomReportPage):
        continue

      placements, depth, width = layout_header_grid(page.resolved_header_rows)

      headers: list[dict[str, Any]] = []
      for header in leaf_headers(placements, depth, width):
        headers.append(
          {
            'content': header.content,
            'text_color': '#000000' if use_black(header.color) else '#ffffff',
            'color': header.color,
          }
        )
      rows = []
      for row in page.rows:
        cells = []
        for cell in row.content:
          cells.append(
            {
              'content': cell.content.timestamp() if cell.data_type == ReportDataType.DATETIME else cell.content,
              'text_color': '#000000' if use_black(cell.color) else '#ffffff',
              'color': cell.color,
              'data_type': cell.data_type.name,
            }
          )
        rows.append(
          {
            'content': cells,
            'compact': row.compact,
          }
        )
      json_page: dict[str, Any] = {
        'name': page.name,
        'headers': headers,
        'rows': rows,
      }

      if page.header_rows:
        json_page['header_rows'] = [
          [
            {
              'content': header.content,
              'text_color': '#000000' if use_black(header.color) else '#ffffff',
              'color': header.color,
              'colspan': header.colspan,
              'rowspan': header.rowspan,
            }
            for header in header_row
          ]
          for header_row in page.header_rows
        ]

      json_pages.append(json_page)

    return {
      'name': self.name,
      'pages': json_pages,
    }

  def _export_xlsx(
    self: Self,
    path: Path | str,
    password: str | None = None,
    msoffice_crypt_path: str | None = None,
  ) -> Path:
    """
    Export to Microsoft Excel (.xlsx)

    :param path: Path to save the report
    :param password: Password to protect the file. Empty or `None` writes a plain file
    :param msoffice_crypt_path: Deprecated and ignored, files are encrypted in memory. Kept for backwards compatibility

    :return: Full path of the exported file

    :raises AttributeError: If a custom page has no builder
    :raises ValueError: If the password is longer than 255 UTF-16 units. Nothing is written in that case
    """
    if msoffice_crypt_path is not None:
      warnings.warn(
        'msoffice_crypt_path is deprecated and ignored, the file is now encrypted in memory',
        DeprecationWarning,
        stacklevel=3,
      )

    if password:
      validate_password(password)

    if isinstance(path, str):
      path = Path(path).resolve()

    full_path = path / self.filename

    buffer = BytesIO()
    book = xlsxwriter.Workbook(buffer, {'in_memory': True})
    # The author is also written as the last editor; created and modified default to the export instant
    book.set_properties({'title': self.name, 'author': XLSX_AUTHOR})

    sheet_names = unique_sheet_names([page.name for page in self.pages])

    for page, sheet_name in zip(self.pages, sheet_names, strict=True):
      sheet = book.add_worksheet(sheet_name)

      if isinstance(page, CustomReportPage):
        if page.extended_builder:
          page.extended_builder(sheet=sheet, workbook=book)

        elif page.builder:
          page.builder(sheet)

        else:
          raise AttributeError('Custom report page must have a builder or extended_builder function')

        sheet.autofit()
        continue

      cells, depth, width = layout_header_grid(page.resolved_header_rows)
      # A page without headers still leaves the first sheet row blank, as it always has
      data_offset = depth or 1

      if page.freeze_header:
        sheet.freeze_panes(data_offset, 0)

      sizes: dict[int, float] = {}

      for placement in cells:
        header = placement.header
        style = book.add_format(
          {
            'align': header.align.value,
            'font_color': '#000000' if use_black(header.color) else '#ffffff',
            'bg_color': header.color,
            'bold': header.bold,
            'valign': 'vcenter',
            'font_size': 11,
            'top': 1,
            'left': 1,
            'right': 1,
            'bottom': 1,
            'font_name': DEFAULT_FONT,
          }
        )

        if placement.is_single:
          # xlsxwriter warns and writes nothing when merge_range gets a single cell
          sheet.write(placement.first_row, placement.first_col, header.content, style)
        else:
          sheet.merge_range(
            placement.first_row,
            placement.first_col,
            placement.last_row,
            placement.last_col,
            header.content,
            style,
          )

        # A label spread over N columns only needs 1/N of the width in each of them
        span = placement.last_col - placement.first_col + 1
        share = len(str(header.content)) * 1.8 / span
        for col in range(placement.first_col, placement.last_col + 1):
          sizes[col] = max(sizes.get(col, 0), share)

      widest_row = max((len(row.content) for row in page.rows), default=0)
      if width and widest_row and widest_row != width:
        log.warning(
          f'Page {page.name!r}: headers declare {width} column(s) but the widest row has {widest_row} cell(s)'
        )

      should_protect = False
      for i, row in enumerate(page.rows):
        for j, cell in enumerate(row.content):
          style = {
            'align': cell.align.value,
            'font_color': '#000000' if use_black(cell.color) else '#ffffff',
            'bg_color': cell.color,
            'bold': cell.bold,
            'valign': 'vcenter',
            'font_size': 11,
            'top': 1,
            'left': 1,
            'right': 1,
            'bottom': 1,
            'font_name': DEFAULT_FONT,
          }

          format_ = book.add_format(style)

          if cell.lock:
            if not should_protect:
              should_protect = True
            format_.set_locked(True)

          value: Any = None

          match cell.data_type:
            case ReportDataType.BOOL:
              value = 'Yes' if cell.content else 'No'

            case ReportDataType.DATETIME:
              value = cell.content.strftime(cell.datetime_format)

            case ReportDataType.INT:
              try:
                value = int(cell.content)
              except ValueError:
                value = cell.content
                log.warning(f'Invalid int value: {cell.content} in cell {i + data_offset}, {j}')

            case ReportDataType.FLOAT:
              try:
                value = float(cell.content)
                format_.set_num_format('0.00')

              except ValueError:
                value = cell.content
                log.warning(f'Invalid float value: {cell.content} in cell {i + data_offset}, {j}')

            case ReportDataType.CURRENCY:
              value = float(cell.content)
              format_.set_num_format(f'"{cell.currency_symbol}" * #,##0.00;[Red]"{cell.currency_symbol}" * #,##0.00')

            case _:
              value = str(cell.content)

          sheet.write(i + data_offset, j, value, format_)

          sizes[j] = max(sizes.get(j, 0), len(str(value)) * 1.2)

        if row.compact:
          sheet.set_row(i + data_offset, None, None, {'level': 1, 'hidden': True})
        else:
          sheet.set_row(i + data_offset, None, None, {'collapsed': True})

      if should_protect:
        sheet.protect()

      for col, size in sizes.items():
        sheet.set_column(col, col, size)

    book.close()

    content = buffer.getvalue()
    if password:
      content = encrypt_xlsx(content, password)

    if full_path.exists():
      log.warning(f'File {full_path} already exists, overwriting it')
      os.remove(full_path)

    with open(full_path, 'wb') as file:
      file.write(content)

    return full_path
