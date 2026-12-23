part of '../tenvio.dart';

/// A [JsonConverter] for the backend `DynamicValue` scalar (a string, a number or a JSON structure).
///
/// It is lenient: scalars pass through untouched, and any [Map] (even a `Map<dynamic, dynamic>`) is converted into a
/// `Map<String, dynamic>`, recursively, so decoding never fails because of the shape of the value.
class TenvioDynamicValueConverter implements JsonConverter<Object?, Object?> {
  /// Creates a [TenvioDynamicValueConverter].
  const TenvioDynamicValueConverter();

  @override
  Object? fromJson(Object? json) => _normalize(json);

  @override
  Object? toJson(Object? object) => object;

  static Object? _normalize(Object? value) {
    if (value is Map) return value.map((key, element) => MapEntry(key.toString(), _normalize(element)));
    if (value is List) return value.map(_normalize).toList();
    return value;
  }
}

/// Immutable definition of a custom property of a [TenvioMatrixItem].
///
/// These properties store additional information about the items, and it is up to the user to define them. The values
/// of the properties are represented in a [TenvioItem] through a `Map<String, dynamic>`, where the key is the name of
/// the property and the value is the value of the property. Use [TenvioCustomPropertyInput] to create or update them.
@freezed
abstract class TenvioCustomProperty with _$TenvioCustomProperty {
  /// Private constructor used by the code generator.
  const TenvioCustomProperty._();

  /// Constructs an immutable [TenvioCustomProperty].
  const factory TenvioCustomProperty({
    /// [name] is the name of the property.
    required String name,

    /// [dataType] is the data type of the property.
    @JsonKey(unknownEnumValue: TenvioPropertyDataType.string) required TenvioPropertyDataType dataType,

    /// [isRequired] is a flag that indicates if the property is required.
    @Default(false) bool isRequired,

    /// [choices] is the list of choices for the property.
    /// Only available when the data type is [TenvioPropertyDataType.choice] or
    /// [TenvioPropertyDataType.multipleChoices].
    @Default([]) List<String> choices,

    /// [minValue] is the minimum value for the property. Only available when the data type is
    /// [TenvioPropertyDataType.number].
    double? minValue,

    /// [maxValue] is the maximum value for the property. Only available when the data type is
    /// [TenvioPropertyDataType.number].
    double? maxValue,

    /// [minLength] is the minimum length for the property. Only available when the data type is
    /// [TenvioPropertyDataType.string].
    int? minLength,

    /// [maxLength] is the maximum length for the property. Only available when the data type is
    /// [TenvioPropertyDataType.string].
    int? maxLength,

    /// [maxFileSize] is the maximum file size for the property. Only available when the data type is
    /// [TenvioPropertyDataType.file].
    int? maxFileSize,

    /// [defaultValue] is the default value for the property. Can be a string, a number or a JSON structure.
    @TenvioDynamicValueConverter() Object? defaultValue,
  }) = _TenvioCustomProperty;

  /// Deserializes a [TenvioCustomProperty] from a JSON map.
  factory TenvioCustomProperty.fromJson(Map<String, dynamic> json) => _$TenvioCustomPropertyFromJson(json);

  // coverage:ignore-start
  /// GraphQL fragment with every field of the backend `TenvioCustomProperty` type.
  static GqlFragment get fragment => GqlFragment(
    name: 'tenvioCustomPropertyFragment',
    onType: 'TenvioCustomProperty',
    fields: [
      GqlField(name: 'name'),
      GqlField(name: 'dataType'),
      GqlField(name: 'isRequired'),
      GqlField(name: 'choices'),
      GqlField(name: 'minValue'),
      GqlField(name: 'maxValue'),
      GqlField(name: 'minLength'),
      GqlField(name: 'maxLength'),
      GqlField(name: 'maxFileSize'),
      GqlField(name: 'defaultValue'),
    ],
  );
  // coverage:ignore-end
}

/// Mutable input data for a custom property of a [TenvioMatrixItemInput].
///
/// It is serialized as the `TenvioCustomPropertyInput` GraphQL input type.
@unfreezed
abstract class TenvioCustomPropertyInput with _$TenvioCustomPropertyInput {
  /// Private constructor used by the code generator.
  TenvioCustomPropertyInput._();

  /// Constructs a mutable [TenvioCustomPropertyInput].
  factory TenvioCustomPropertyInput({
    /// [name] is the name of the property. Defaults to an empty string.
    @Default('') String name,

    /// [dataType] is the data type of the property. Defaults to [TenvioPropertyDataType.string].
    @JsonKey(unknownEnumValue: TenvioPropertyDataType.string)
    @Default(TenvioPropertyDataType.string)
    TenvioPropertyDataType dataType,

    /// [isRequired] is a flag that indicates if the property is required. Defaults to `false`.
    @Default(false) bool isRequired,

    /// [choices] is the list of choices for the property. Defaults to an empty list.
    @Default([]) List<String> choices,

    /// [minValue] is the minimum value for the property.
    double? minValue,

    /// [maxValue] is the maximum value for the property.
    double? maxValue,

    /// [minLength] is the minimum length for the property.
    int? minLength,

    /// [maxLength] is the maximum length for the property.
    int? maxLength,

    /// [maxFileSize] is the maximum file size for the property.
    int? maxFileSize,

    /// [defaultValue] is the default value for the property. Can be a string, a number or a JSON structure.
    @TenvioDynamicValueConverter() Object? defaultValue,
  }) = _TenvioCustomPropertyInput;

  /// Deserializes a [TenvioCustomPropertyInput] from a JSON map.
  factory TenvioCustomPropertyInput.fromJson(Map<String, dynamic> json) => _$TenvioCustomPropertyInputFromJson(json);
}
