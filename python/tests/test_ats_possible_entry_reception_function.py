from datetime import timedelta

from layrz_sdk.entities import AtsEntry, AtsPossibleEntry, AtsReception, Function


def test_possible_entry_id() -> None:
  entry = AtsPossibleEntry.model_validate({'id': 7, 'start_at': 1700000000, 'end_at': None})
  assert entry.pk == 7
  assert entry.model_dump()['id'] == 7


def test_reception_is_calculated() -> None:
  reception = AtsReception.model_validate({'id': 1, 'received_at': 1700000000})
  assert reception.is_calculated is False
  assert AtsReception.model_validate({'id': 1, 'is_calculated': True}).model_dump()['is_calculated'] is True


def test_function_roundtrip() -> None:
  fn = Function.model_validate(
    {
      'id': 3,
      'name': 'fn',
      'maximum_time': 90.5,
      'minutes_delta': 300,
      'algorithm_id': 9,
      'external_identifiers': ['a'],
    }
  )
  assert fn.maximum_time == timedelta(seconds=90.5)
  dumped = fn.model_dump()
  assert dumped['maximum_time'] == 90.5
  assert dumped['minutes_delta'] == 300.0
  assert dumped['owner_id'] is None
  assert dumped['id'] == 3
  assert Function.model_validate(dumped) == fn
  assert Function.model_validate({'id': 1, 'name': 'x', 'algorithm_id': 1}).model_dump()['maximum_time'] is None


def test_entry_density_none() -> None:
  entry = AtsEntry.model_validate({'id': 1})
  assert entry.density is None
