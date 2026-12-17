"""Trigger fixture cases (current repository Python SDK)."""

from __future__ import annotations

from typing import Any

from layrz_sdk.entities.trigger import Trigger

from common import Json, run_case


def trigger_row(**overrides: Any) -> Json:
  """Build a minimal trigger payload.

  Args:
    **overrides: Keys replacing or extending the defaults.

  Returns:
    The payload dict.
  """
  row: Json = {'id': 1, 'name': 'Overspeed', 'code': 'OVR'}
  row.update(overrides)
  return row


def _validate(row: Json) -> Json:
  """Validate a trigger payload and dump it by alias."""
  return Trigger.model_validate(row).model_dump(mode='json', by_alias=True)


FULL: Json = {
  'id': 42,
  'name': 'Full trigger',
  'code': 'FULL',
  'cooldown_time': 90.5,
  'type': 'FORMULA',
  'presence_type': 'BOTH',
  'case_type': 'ON_COMMENT_PATTERN',
  'case_comment_pattern': 'CONTAINS',
  'case_comment_value': 'fixed',
  'exact_hour': '08:30:15',
  'crontab_format': '*/5 * * * *',
  'weekdays': ['MON', 'WED', 'SUN'],
  'is_plain_crontab': True,
  'timezone_id': 12,
  'parameters': ['engine.on', 'position.speed'],
  'manual_action_fields': [{'name': 'a', 'kind': 'TEXT'}, {'name': 'b', 'required': True}],
  'formula': "GET_PARAM('position.speed') > 100",
  'script': 'def validate(): pass',
  'is_legacy': True,
  'priority': 3,
  'color': '#FF0000',
  'sequence': 7,
  'care_protocol_id': 9,
  'has_case_expirity': True,
  'when_case_expires_delta': 3600.0,
  'should_stack': True,
  'stack_upper_limit': 5,
  'owner_id': 2,
  'search_time_delta': 600,
  'is_paused': True,
  'should_generate_locator': True,
  'locator_expires_delta': 86400.25,
  'locator_expires_triggers_ids': [3, 4],
  'locator_geofences_ids': [10, 11],
  'locator_customization_id': 6,
}


def build() -> list[Json]:
  """Build all Trigger cases.

  Returns:
    The list of fixture records.
  """
  rows: list[tuple[str, Json]] = [
    ('minimal', trigger_row()),
    ('full', dict(FULL)),
    ('type_null', trigger_row(type=None)),
    ('kind_presence', trigger_row(type='PRESENCEINGEOFENCE', presence_type='ENTRANCE', locator_geofences_ids=[1])),
    ('kind_exact_time', trigger_row(type='EXACTTIME', exact_hour='23:59:59', weekdays=['SAT'], timezone_id=1)),
    ('exact_hour_microseconds', trigger_row(type='EXACTTIME', exact_hour='08:30:00.250000')),
    ('kind_python_script', trigger_row(type='PYTHONSCRIPT', script='print(1)')),
    ('kind_cases_changes', trigger_row(type='CASES_CHANGES', case_type='ON_CLOSE')),
    ('kind_nested', trigger_row(type='NESTED_TRIGGERS')),
    ('kind_manual_action', trigger_row(type='MANUAL_ACTION', manual_action_fields=[{'a': 1}])),
    ('manual_action_fields_not_a_list', trigger_row(manual_action_fields='nope')),
    ('manual_action_fields_null', trigger_row(manual_action_fields=None)),
    ('cooldown_integer', trigger_row(cooldown_time=60)),
    ('cooldown_fractional', trigger_row(cooldown_time=0.5)),
    ('cooldown_zero', trigger_row(cooldown_time=0)),
    ('when_case_expires_delta_zero', trigger_row(has_case_expirity=True, when_case_expires_delta=0)),
    ('search_time_delta_zero', trigger_row(search_time_delta=0)),
    ('locator_expires_delta_zero', trigger_row(locator_expires_delta=0)),
    ('deltas_fractional', trigger_row(when_case_expires_delta=0.001, search_time_delta=1e-06, locator_expires_delta=1e6)),
    ('priority_string', trigger_row(priority='5')),
    ('priority_invalid', trigger_row(priority='abc')),
    ('color_null', trigger_row(color=None)),
    ('color_absent_default', trigger_row()),
    ('has_case_expirity_true', trigger_row(has_case_expirity=True)),
    ('sequence_zero_explicit', trigger_row(sequence=0)),
    ('is_plain_crontab_false_explicit', trigger_row(is_plain_crontab=False)),
    ('unicode_name', trigger_row(name='Exceso de velocidad ñ ü 日本', code='ÑÜ')),
  ]
  return [run_case(name, row, _validate) for name, row in rows]
