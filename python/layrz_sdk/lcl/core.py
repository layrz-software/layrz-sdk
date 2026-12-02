"""Layrz Compute Language SDK. The interpreter lives in a Go shared library, see `layrz_sdk.lcl._native`."""

import json
import warnings
from functools import lru_cache
from importlib import metadata
from typing import Any, Optional

from . import _native

INVALID_ARGUMENTS = 'Invalid arguments - {e}'


@lru_cache(maxsize=1)
def _sdk_version() -> str:
  """
  Returns the installed layrz-sdk version.

  :return: The distribution version, or `unknown` when the package metadata is not installed.
  :rtype: str
  """
  try:
    return metadata.version('layrz_sdk')
  except metadata.PackageNotFoundError:
    return 'unknown'


class LclCore:
  """Layrz Compute Language SDK"""

  def __init__(
    self,
    script: str = '',
    sensors: dict[str, Any] | None = None,
    previous_sensors: dict[str, Any] | None = None,
    payload: dict[str, Any] | None = None,
    asset_constants: Optional[dict[str, Any]] = None,
    custom_fields: Optional[dict[str, Any]] = None,
  ) -> None:
    """
    Creates a new instance of LclCore

    :param script: Script to be executed
    :type script: str
    :param sensors: Sensors dictionary
    :type sensors: Optional[dict[str, Any]]
    :param previous_sensors: Previous sensors dictionary
    :type previous_sensors: Optional[dict[str, Any]]
    :param payload: Payload dictionary
    :type payload: Optional[dict[str, Any]]
    :param asset_constants: Asset constants dictionary
    :type asset_constants: Optional[dict[str, Any]]
    :param custom_fields: Custom fields dictionary
    :type custom_fields: Optional[dict[str, Any]]

    :return: None
    :rtype: None
    """
    self._sensors = {} if sensors is None else sensors
    self._previous_sensors = {} if previous_sensors is None else previous_sensors
    self._payload = {} if payload is None else payload
    self._asset_constants = {} if asset_constants is None else asset_constants
    self._custom_fields = {} if custom_fields is None else custom_fields
    self._script = script

  def perform(
    self,
    additional_globals: Optional[dict[str, Any]] = None,
    additional_locals: Optional[dict[str, Any]] = None,
  ) -> str:
    """
    Perform script using Layrz Compute Language

    :param additional_globals: Deprecated since 4.35.0, ignored by the Go engine.
    :type additional_globals: Optional[dict[str, Any]]
    :param additional_locals: Deprecated since 4.35.0, ignored by the Go engine.
    :type additional_locals: Optional[dict[str, Any]]

    :return: Result of the script in JSON format
    :rtype: str
    :raises ImportError: When the native LCL library is not available.
    """
    if additional_globals is not None or additional_locals is not None:
      warnings.warn(
        'The additional_globals and additional_locals arguments of LclCore.perform() are deprecated since '
        '4.35.0, are ignored by the Go engine and will be removed in a future major version.',
        DeprecationWarning,
        stacklevel=2,
      )

    try:
      request = json.dumps(
        {
          'script': self._script,
          'sensors': self._sensors,
          'previous_sensors': self._previous_sensors,
          'payload': self._payload,
          'asset_constants': self._asset_constants,
          'custom_fields': self._custom_fields,
          'sdk_version': _sdk_version(),
        },
        allow_nan=True,
      )
    except (TypeError, ValueError, RecursionError) as err:
      return json.dumps(INVALID_ARGUMENTS.format(e=err))

    return _native.perform(request)
