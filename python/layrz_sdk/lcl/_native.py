"""Loader for the native LCL engine (a Go shared library driven through `ctypes`)."""

import ctypes
import glob
import os
import platform
import sys
import threading
from pathlib import Path

LIBRARY_ENV_VAR = 'LAYRZ_SDK_LCL_LIB'
"""Environment variable holding an absolute path that overrides the bundled library."""

_LIBRARY_STEM = 'liblayrz_lcl'
_BUILD_HINT = (
  'The LCL engine is a native library that ships inside the platform wheels. If you installed from a source '
  'distribution or a git checkout, it is compiled during installation and needs Go (the version declared in '
  'go/go.mod), a C compiler and CGO_ENABLED=1. To build it manually run `make -C go cabi OUT=<path>` and either '
  f'copy the result to `layrz_sdk/_lib/` or point the {LIBRARY_ENV_VAR} environment variable at it.'
)

_MUSL_MESSAGE = (
  'The LCL engine (LclCore.perform) is not supported on musl-based systems such as Alpine Linux: the Go shared '
  'library behind it cannot be loaded there (Go c-shared libraries use initial-exec TLS, which musl rejects). Use a '
  f'glibc-based image such as python:3.13-slim. The {LIBRARY_ENV_VAR} override cannot work around this limitation.'
)

_lock = threading.Lock()
_library: ctypes.CDLL | None = None


def _is_musl() -> bool:
  """
  Detects whether the running Linux system uses the musl C library (for example Alpine Linux).

  The system is considered musl when `platform.libc_ver()` does not report glibc and a musl dynamic loader
  (`/lib/ld-musl-*.so.1`) is present. Always False on non-Linux platforms.

  :return: True on musl-based Linux systems.
  :rtype: bool
  """
  if not sys.platform.startswith('linux'):
    return False
  if platform.libc_ver()[0] == 'glibc':
    return False
  return bool(glob.glob('/lib/ld-musl-*.so.1') or glob.glob('/usr/lib/ld-musl-*.so.1'))


def library_filename() -> str:
  """
  Returns the file name of the shared library for the running platform.

  :return: `liblayrz_lcl.so`, `liblayrz_lcl.dylib` or `liblayrz_lcl.dll`.
  :rtype: str
  """
  if sys.platform == 'win32':
    return f'{_LIBRARY_STEM}.dll'
  if sys.platform == 'darwin':
    return f'{_LIBRARY_STEM}.dylib'
  return f'{_LIBRARY_STEM}.so'


def library_path() -> Path:
  """
  Resolves the path of the shared library, honoring the `LAYRZ_SDK_LCL_LIB` override.

  :return: Path where the library is expected (it may not exist).
  :rtype: Path
  """
  override = os.environ.get(LIBRARY_ENV_VAR)
  if override:
    return Path(override)
  return Path(__file__).resolve().parent.parent / '_lib' / library_filename()


def _load() -> ctypes.CDLL:
  """
  Opens the shared library and declares the C signatures of its exported functions.

  :return: The configured library handle.
  :rtype: ctypes.CDLL
  :raises ImportError: When the system is musl-based, or the library is missing or cannot be loaded.
  """
  if _is_musl():
    raise ImportError(_MUSL_MESSAGE)

  path = library_path()
  if not path.is_file():
    raise ImportError(f'Layrz SDK LCL native library not found at {path}. {_BUILD_HINT}')

  try:
    lib = ctypes.CDLL(str(path))
  except OSError as err:
    raise ImportError(f'Layrz SDK LCL native library at {path} could not be loaded: {err}. {_BUILD_HINT}') from err

  lib.LclPerform.restype = ctypes.c_void_p
  lib.LclPerform.argtypes = [ctypes.c_char_p]
  lib.LclFree.restype = None
  lib.LclFree.argtypes = [ctypes.c_void_p]
  return lib


def get_library() -> ctypes.CDLL:
  """
  Returns the shared library, loading it on first use. Thread-safe.

  :return: The configured library handle.
  :rtype: ctypes.CDLL
  :raises ImportError: When the library is missing or cannot be loaded.
  """
  global _library
  if _library is None:
    with _lock:
      if _library is None:
        _library = _load()
  return _library


def is_loaded() -> bool:
  """
  Tells whether the shared library has already been loaded.

  :return: True once the first call to `get_library` succeeded.
  :rtype: bool
  """
  return _library is not None


def reset() -> None:
  """
  Forgets the loaded library so the next call loads it again (re-reading the environment override).

  :return: None
  :rtype: None
  """
  global _library
  with _lock:
    _library = None


def perform(request: str) -> str:
  """
  Sends a JSON request to the Go engine and returns its JSON-encoded result.

  :param request: UTF-8 JSON request document understood by `LclPerform`.
  :type request: str
  :return: The JSON-encoded result string produced by the engine.
  :rtype: str
  :raises ImportError: When the native library is unavailable.
  """
  lib = get_library()
  pointer = lib.LclPerform(request.encode('utf-8'))
  if not pointer:
    raise RuntimeError('LclPerform returned NULL')
  try:
    return ctypes.string_at(pointer).decode('utf-8')
  finally:
    lib.LclFree(pointer)
