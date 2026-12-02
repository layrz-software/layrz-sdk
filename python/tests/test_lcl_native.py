"""Tests for the native LCL loader and the `LclCore` wrapper behavior."""

import json
import subprocess
import sys
from collections.abc import Iterator
from pathlib import Path

import pytest

from layrz_sdk.lcl import _native
from layrz_sdk.lcl.core import LclCore


@pytest.fixture(autouse=True)
def _fresh_loader() -> Iterator[None]:
  """Resets the cached library so each test loads it from scratch."""
  _native.reset()
  yield
  _native.reset()


def test_deprecated_arguments_warn_and_are_ignored() -> None:
  lcl = LclCore(script="GET_PARAM('a')", payload={'a': 1})
  with pytest.warns(DeprecationWarning, match='4.35.0') as record:
    assert lcl.perform(additional_globals={'x': 1}) == '1'
  assert record[0].filename == __file__

  with pytest.warns(DeprecationWarning, match='ignored'):
    assert lcl.perform(additional_locals={}) == '1'


def test_no_warning_without_deprecated_arguments(recwarn: pytest.WarningsRecorder) -> None:
  assert LclCore(script="GET_PARAM('a')", payload={'a': 1}).perform() == '1'
  assert not [w for w in recwarn if issubclass(w.category, DeprecationWarning)]


def test_library_is_loaded_lazily() -> None:
  code = (
    'import layrz_sdk, layrz_sdk.lcl as l; from layrz_sdk.lcl import _native as n; '
    "assert not n.is_loaded(); l.LclCore(script='1').perform(); assert n.is_loaded()"
  )
  subprocess.run([sys.executable, '-I', '-c', code], check=True)
  assert not _native.is_loaded()
  LclCore(script='1').perform()
  assert _native.is_loaded()


def test_env_override_points_to_library(monkeypatch: pytest.MonkeyPatch, tmp_path: Path) -> None:
  bundled = _native.library_path()
  assert bundled.is_file()

  missing = tmp_path / 'missing.so'
  monkeypatch.setenv(_native.LIBRARY_ENV_VAR, str(missing))
  assert _native.library_path() == missing
  with pytest.raises(ImportError, match='make -C go cabi'):
    LclCore(script='1').perform()

  monkeypatch.setenv(_native.LIBRARY_ENV_VAR, str(bundled))
  _native.reset()
  assert LclCore(script='1').perform() == '1'


def test_non_json_serializable_input_returns_invalid_arguments() -> None:
  result = LclCore(script='1', payload={'a': object()}).perform()
  assert json.loads(result).startswith('Invalid arguments - ')


def test_nan_and_int_float_are_preserved() -> None:
  assert LclCore(script="GET_PARAM('a')", payload={'a': 3}).perform() == '3'
  assert LclCore(script="GET_PARAM('a')", payload={'a': 3.5}).perform() == '3.5'


def test_musl_guard_raises_clear_error_on_perform(monkeypatch: pytest.MonkeyPatch) -> None:
  monkeypatch.setattr(_native, '_is_musl', lambda: True)
  with pytest.raises(ImportError, match='not supported on musl') as info:
    LclCore(script='1').perform()
  assert 'python:3.13-slim' in str(info.value)
  assert not _native.is_loaded()


def test_musl_guard_ignores_library_override(monkeypatch: pytest.MonkeyPatch) -> None:
  monkeypatch.setenv(_native.LIBRARY_ENV_VAR, str(_native.library_path()))
  monkeypatch.setattr(_native, '_is_musl', lambda: True)
  with pytest.raises(ImportError, match='not supported on musl'):
    _native.get_library()


def test_import_still_works_on_musl() -> None:
  code = (
    'import layrz_sdk, layrz_sdk.lcl as l; from layrz_sdk.lcl import _native as n; '
    'n._is_musl = lambda: True; assert not n.is_loaded(); '
    "\ntry:\n  l.LclCore(script='1').perform()\nexcept ImportError as e:\n  assert 'musl' in str(e)"
    '\nelse:\n  raise SystemExit(1)'
  )
  subprocess.run([sys.executable, '-I', '-c', code], check=True)


def test_glibc_path_is_unchanged(monkeypatch: pytest.MonkeyPatch) -> None:
  monkeypatch.setattr(_native, '_is_musl', lambda: False)
  assert LclCore(script='1').perform() == '1'
  assert _native.is_loaded()


def test_is_musl_detection(monkeypatch: pytest.MonkeyPatch) -> None:
  monkeypatch.setattr(_native.sys, 'platform', 'darwin')
  assert not _native._is_musl()

  monkeypatch.setattr(_native.sys, 'platform', 'linux')
  monkeypatch.setattr(_native.platform, 'libc_ver', lambda: ('glibc', '2.39'))
  assert not _native._is_musl()

  monkeypatch.setattr(_native.platform, 'libc_ver', lambda: ('', ''))
  monkeypatch.setattr(_native.glob, 'glob', lambda pattern: ['/lib/ld-musl-x86_64.so.1'])
  assert _native._is_musl()

  monkeypatch.setattr(_native.glob, 'glob', lambda pattern: [])
  assert not _native._is_musl()
