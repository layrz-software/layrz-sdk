"""Document properties of the Microsoft Excel export, shared with the Go engine"""

import zipfile
from datetime import UTC, datetime, timedelta
from pathlib import Path
from xml.etree import ElementTree

from layrz_sdk.entities import Report, ReportCol, ReportFormat, ReportHeader, ReportPage, ReportRow
from layrz_sdk.entities.report.report import XLSX_AUTHOR

NS = {
  'cp': 'http://schemas.openxmlformats.org/package/2006/metadata/core-properties',
  'dc': 'http://purl.org/dc/elements/1.1/',
  'dcterms': 'http://purl.org/dc/terms/',
  'ep': 'http://schemas.openxmlformats.org/officeDocument/2006/extended-properties',
}


def _export(tmp_path: Path) -> Path:
  page = ReportPage(
    name='Trips',
    headers=[ReportHeader(content='H')],
    rows=[ReportRow(content=[ReportCol(content='hello')])],
  )
  return Report(name='Route export', pages=[page]).export(path=tmp_path, export_format=ReportFormat.MICROSOFT_EXCEL)


def _part(path: Path, name: str) -> ElementTree.Element:
  with zipfile.ZipFile(path) as archive:
    return ElementTree.fromstring(archive.read(name))


def test_export_xlsx_sets_the_document_properties(tmp_path: Path) -> None:
  before = datetime.now(UTC).replace(microsecond=0)
  path = _export(tmp_path)
  after = datetime.now(UTC)

  core = _part(path, 'docProps/core.xml')
  assert core.findtext('dc:title', namespaces=NS) == 'Route export'
  assert core.findtext('dc:creator', namespaces=NS) == XLSX_AUTHOR
  assert core.findtext('cp:lastModifiedBy', namespaces=NS) == XLSX_AUTHOR

  created = core.findtext('dcterms:created', namespaces=NS)
  assert created == core.findtext('dcterms:modified', namespaces=NS)
  assert created is not None and created.endswith('Z')
  stamp = datetime.fromisoformat(created)
  assert before <= stamp <= after + timedelta(seconds=1)

  app = _part(path, 'docProps/app.xml')
  assert app.findtext('ep:Application', namespaces=NS) == 'Microsoft Excel'
  assert app.findtext('ep:AppVersion', namespaces=NS) == '12.0000'
