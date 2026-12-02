"""Build hooks that compile the Go LCL engine into a shared library and package it with the SDK."""

import glob
import os
import platform
import re
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

from setuptools import Distribution, setup
from setuptools.command.bdist_wheel import bdist_wheel
from setuptools.command.build_py import build_py
from setuptools.command.sdist import sdist

ROOT = Path(__file__).resolve().parent
MONOREPO_GO = ROOT.parent / 'go'
EMBEDDED_GO = ROOT / '_go'
PACKAGE = 'layrz_sdk'
LIBRARY_STEM = 'liblayrz_lcl'
GO_PACKAGES = ('lcl', 'lcl/internal/tzdb', 'cabi')
GO_DATA_FILES = ('zoneinfo.zip', 'VERSION')


def is_musl() -> bool:
  """
  Detects whether the build host uses the musl C library (for example Alpine Linux).

  Mirrors `layrz_sdk.lcl._native._is_musl`: musl when `platform.libc_ver()` does not report glibc and a musl dynamic
  loader (`/lib/ld-musl-*.so.1`) is present. Always False on non-Linux hosts.

  :return: True on musl-based Linux hosts.
  :rtype: bool
  """
  if not sys.platform.startswith('linux'):
    return False
  if platform.libc_ver()[0] == 'glibc':
    return False
  return bool(glob.glob('/lib/ld-musl-*.so.1') or glob.glob('/usr/lib/ld-musl-*.so.1'))


def library_filename() -> str:
  """
  Returns the shared library file name for the target platform (`GOOS` wins over the host).

  :return: `liblayrz_lcl.so`, `.dylib` or `.dll`.
  :rtype: str
  """
  goos = os.environ.get('GOOS') or {'win32': 'windows', 'darwin': 'darwin'}.get(sys.platform, 'linux')
  return f'{LIBRARY_STEM}.' + {'windows': 'dll', 'darwin': 'dylib'}.get(goos, 'so')


def find_go_source() -> Path:
  """
  Locates the Go source tree: the monorepo `../go` when present, else the copy embedded in the sdist.

  :return: Directory holding `go.mod`, `lcl/` and `cabi/`.
  :rtype: Path
  :raises RuntimeError: When neither location exists.
  """
  for candidate in (MONOREPO_GO, EMBEDDED_GO):
    if (candidate / 'go.mod').is_file() and (candidate / 'cabi').is_dir():
      return candidate
  raise RuntimeError(f'Go source for the LCL engine not found (looked in {MONOREPO_GO} and {EMBEDDED_GO}).')


def build_library(destination: Path) -> Path | None:
  """
  Compiles the Go C-ABI package into a shared library inside `destination`.

  Honors the usual Go and cgo environment (CGO_ENABLED, CGO_CFLAGS, CGO_LDFLAGS, GOOS, GOARCH,
  MACOSX_DEPLOYMENT_TARGET, ...); CGO_ENABLED defaults to 1 because c-shared requires it.

  :param destination: Directory that receives the library (created if missing).
  :type destination: Path
  :return: Path of the compiled library, or None when the build is skipped (musl hosts, where the library cannot be
    loaded at runtime).
  :rtype: Path | None
  :raises RuntimeError: When `go` is missing or the build fails.
  """
  if is_musl():
    sys.stderr.write(
      'layrz-sdk: musl-based system detected (e.g. Alpine). Skipping the native LCL engine build because it cannot be '
      'loaded on musl; LclCore.perform will raise ImportError. The rest of the SDK works normally.\n'
    )
    return None

  go = shutil.which('go')
  if go is None:
    raise RuntimeError(
      'Building layrz-sdk requires the Go toolchain (version declared in go/go.mod, https://go.dev/dl/) and a C '
      'compiler, but `go` was not found on PATH. Install Go or use a platform with a prebuilt wheel.'
    )

  source = find_go_source()
  destination.mkdir(parents=True, exist_ok=True)
  env = dict(os.environ)
  env.setdefault('CGO_ENABLED', '1')

  with tempfile.TemporaryDirectory() as tmp:
    output = Path(tmp) / library_filename()
    command = [go, 'build', '-buildmode=c-shared', '-trimpath', '-ldflags', '-s -w', '-o', str(output), './cabi']
    result = subprocess.run(command, cwd=source, env=env, capture_output=True, text=True)
    if result.returncode != 0:
      raise RuntimeError(
        f'Failed to compile the LCL engine with `{" ".join(command)}` in {source} '
        f'(needs a C compiler and CGO_ENABLED=1):\n{result.stdout}{result.stderr}'
      )
    target = destination / library_filename()
    shutil.copy2(output, target)
  return target


class BuildPy(build_py):
  """`build_py` that also compiles the native library into the build tree (and the source tree if editable)."""

  def run(self) -> None:
    """
    Runs the regular build, then compiles the library into `build_lib` or, for editable installs, the source tree.

    :return: None
    :rtype: None
    """
    super().run()
    if getattr(self, 'editable_mode', False):
      build_library(ROOT / PACKAGE / '_lib')
    else:
      build_library(Path(self.build_lib) / PACKAGE / '_lib')


class Sdist(sdist):
  """`sdist` that embeds the minimal Go source needed to compile the library without the monorepo."""

  def run(self) -> None:
    """
    Copies the Go source into `_go/`, builds the sdist and removes the temporary copy.

    :return: None
    :rtype: None
    """
    embed_go_source()
    try:
      super().run()
    finally:
      shutil.rmtree(EMBEDDED_GO, ignore_errors=True)


def embed_go_source() -> None:
  """
  Writes `_go/` with a minimal go.mod and the non-test sources of `lcl/` and `cabi/`
  plus the embedded data files (`GO_DATA_FILES`) of `lcl/internal/tzdb/`.

  The go.mod keeps only the module path and Go version because the engine imports the standard library only,
  so no third-party module (or network access) is needed at install time.

  :return: None
  :rtype: None
  :raises RuntimeError: When the monorepo Go source is not available.
  """
  if not (MONOREPO_GO / 'go.mod').is_file():
    raise RuntimeError(f'Cannot build an sdist without the monorepo Go source at {MONOREPO_GO}.')

  shutil.rmtree(EMBEDDED_GO, ignore_errors=True)
  EMBEDDED_GO.mkdir()
  go_mod = (MONOREPO_GO / 'go.mod').read_text(encoding='utf-8')
  matches = (re.search(rf'^{key}\s+\S+$', go_mod, re.M) for key in ('module', 'go', 'toolchain'))
  kept = [match.group(0) for match in matches if match]
  (EMBEDDED_GO / 'go.mod').write_text('\n\n'.join(kept) + '\n', encoding='utf-8')
  for package in GO_PACKAGES:
    (EMBEDDED_GO / package).mkdir(parents=True)
    for file in sorted((MONOREPO_GO / package).glob('*.go')):
      if not file.name.endswith('_test.go'):
        shutil.copy2(file, EMBEDDED_GO / package / file.name)
    for name in GO_DATA_FILES:
      data_file = MONOREPO_GO / package / name
      if data_file.is_file():
        shutil.copy2(data_file, EMBEDDED_GO / package / name)


class BinaryDistribution(Distribution):
  """Distribution flagged as having native code so wheels get a platform tag."""

  def has_ext_modules(self) -> bool:
    """
    Reports native content even though no `Extension` is declared.

    :return: Always True.
    :rtype: bool
    """
    return True


class BdistWheel(bdist_wheel):
  """`bdist_wheel` producing `py3-none-<platform>` wheels (ctypes is independent of the CPython ABI)."""

  def finalize_options(self) -> None:
    """
    Marks the wheel as non-pure.

    :return: None
    :rtype: None
    """
    super().finalize_options()
    self.root_is_pure = False

  def get_tag(self) -> tuple[str, str, str]:
    """
    Returns the wheel tag with the platform part computed by setuptools.

    :return: `('py3', 'none', <platform>)`.
    :rtype: tuple[str, str, str]
    """
    _, _, plat = super().get_tag()
    return 'py3', 'none', plat


setup(
  distclass=BinaryDistribution,
  cmdclass={'build_py': BuildPy, 'sdist': Sdist, 'bdist_wheel': BdistWheel},
)
