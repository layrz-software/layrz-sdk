part of '../../tenvio.dart';

/// The desired format of a generated label (item, package or dispatch guide).
///
/// Each value is serialized to JSON as an uppercase string. Use [toJson] and [fromJson] to convert between enum and
/// wire format.
/// [fromJson] returns `null` when the value is not recognized.
@JsonEnum(alwaysCreate: true)
enum LabelFormat {
  /// [standard] represents the standard label format.
  /// Layrz API Reference: `STANDARD`
  @JsonValue('STANDARD')
  standard,
  ;

  /// Returns the JSON representation of this value.
  @override
  String toString() => toJson();

  /// Converts this value to its wire JSON string.
  String toJson() => _$LabelFormatEnumMap[this]!;

  /// Converts a JSON string to a [LabelFormat], returns `null` when it is not recognized.
  static LabelFormat? fromJson(String json) =>
      _$LabelFormatEnumMap.entries.firstWhereOrNull((element) => element.value == json)?.key;
}
