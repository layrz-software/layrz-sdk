part of '../../tenvio.dart';

/// The data type of a [TenvioCustomProperty]. Read carefully the documentation of each data type to understand how to use it.
///
/// If deserialization encounters an unknown value, it defaults to [string].
///
/// Each value is serialized to JSON as an uppercase string. Use [toJson] and [fromJson] to convert between enum and
/// wire format.
@JsonEnum(alwaysCreate: true)
enum TenvioPropertyDataType {
  /// [string] represents a string data type.
  /// Layrz API Reference: `STRING`
  @JsonValue('STRING')
  string,

  /// [number] represents a number data type.
  /// Layrz API Reference: `NUMBER`
  @JsonValue('NUMBER')
  number,

  /// [boolean] represents a boolean data type.
  /// Layrz API Reference: `BOOLEAN`
  @JsonValue('BOOLEAN')
  boolean,

  /// [date] represents a date data type.
  /// Layrz API Reference: `DATE`
  @JsonValue('DATE')
  date,

  /// [time] represents a time data type.
  /// Layrz API Reference: `TIME`
  @JsonValue('TIME')
  time,

  /// [dateTime] represents a date and time data type.
  /// Layrz API Reference: `DATETIME`
  @JsonValue('DATETIME')
  dateTime,

  /// [choice] represents a choice data type.
  /// Layrz API Reference: `CHOICE`
  @JsonValue('CHOICE')
  choice,

  /// [file] represents a file data type.
  /// Layrz API Reference: `FILE`
  @JsonValue('FILE')
  file,

  /// [multipleChoices] represents a multiple choice data type.
  /// Layrz API Reference: `MULTIPLE_CHOICES`
  @JsonValue('MULTIPLE_CHOICES')
  multipleChoices,
  ;

  /// Returns the JSON representation of this value.
  @override
  String toString() => toJson();

  /// Converts this value to its wire JSON string.
  String toJson() => _$TenvioPropertyDataTypeEnumMap[this]!;

  /// Converts a JSON string to a [TenvioPropertyDataType], returns [string] when it is not recognized.
  static TenvioPropertyDataType fromJson(String json) =>
      _$TenvioPropertyDataTypeEnumMap.entries.firstWhereOrNull((element) => element.value == json)?.key ??
      TenvioPropertyDataType.string;
}
