part of '../../tenvio.dart';

/// The lifecycle status of a [TenvioItem].
///
/// Each value is serialized to JSON as an uppercase string. Use [toJson] and [fromJson] to convert between enum and
/// wire format.
/// [fromJson] returns `null` when the value is not recognized.
@JsonEnum(alwaysCreate: true)
enum TenvioItemStatus {
  /// [available] refers that the item is available.
  /// Layrz API Reference: `AVAILABLE`
  @JsonValue('AVAILABLE')
  available,

  /// [reserved] refers that the item is reserved by an order.
  /// Layrz API Reference: `RESERVED`
  @JsonValue('RESERVED')
  reserved,

  /// [packaged] refers that the item is inside a package.
  /// Layrz API Reference: `PACKAGED`
  @JsonValue('PACKAGED')
  packaged,

  /// [dispatched] refers that the item was dispatched.
  /// Layrz API Reference: `DISPATCHED`
  @JsonValue('DISPATCHED')
  dispatched,

  /// [delivered] refers that the item was delivered.
  /// Layrz API Reference: `DELIVERED`
  @JsonValue('DELIVERED')
  delivered,

  /// [returned] refers that the item was returned.
  /// Layrz API Reference: `RETURNED`
  @JsonValue('RETURNED')
  returned,
  ;

  /// Returns the JSON representation of this value.
  @override
  String toString() => toJson();

  /// Converts this value to its wire JSON string.
  String toJson() => _$TenvioItemStatusEnumMap[this]!;

  /// Converts a JSON string to a [TenvioItemStatus], returns `null` when it is not recognized.
  static TenvioItemStatus? fromJson(String json) =>
      _$TenvioItemStatusEnumMap.entries.firstWhereOrNull((element) => element.value == json)?.key;
}

/// Decodes a nullable [TenvioItemStatus] for the models: a missing or unrecognized value is `null`.
TenvioItemStatus? _tenvioItemStatusFromJson(String? value) => value == null ? null : TenvioItemStatus.fromJson(value);
