part of '../../tenvio.dart';

/// The physical location of a [TenvioItem].
///
/// If deserialization encounters an unknown value, it defaults to [unknown].
///
/// Each value is serialized to JSON as an uppercase string. Use [toJson] and [fromJson] to convert between enum and
/// wire format.
///
/// The [unknown] value is only a decoding fallback, it is never sent to the API: the `*Input` models omit it.
@JsonEnum(alwaysCreate: true)
enum TenvioItemLocation {
  /// [inWarehouse] refers that the item is in the warehouse.
  /// Layrz API Reference: `IN_WAREHOUSE`
  @JsonValue('IN_WAREHOUSE')
  inWarehouse,

  /// [atCustomer] refers that the item is at the customer.
  /// Layrz API Reference: `AT_CUSTOMER`
  @JsonValue('AT_CUSTOMER')
  atCustomer,

  /// [dispatched] refers that the item is dispatched.
  /// Layrz API Reference: `DISPATCHED`
  @JsonValue('DISPATCHED')
  dispatched,

  /// [inPackage] refers that the item is in a package.
  /// Layrz API Reference: `IN_PACKAGE`
  @JsonValue('IN_PACKAGE')
  inPackage,

  /// [unknown] is the fallback used when an unrecognized value is received.
  @JsonValue('UNKNOWN')
  unknown,
  ;

  /// Returns the JSON representation of this value.
  @override
  String toString() => toJson();

  /// Converts this value to its wire JSON string, `UNKNOWN` for [unknown].
  String toJson() => _$TenvioItemLocationEnumMap[this] ?? 'UNKNOWN';

  /// Converts a JSON string to a [TenvioItemLocation], returns [unknown] when it is not recognized.
  static TenvioItemLocation fromJson(String json) =>
      _$TenvioItemLocationEnumMap.entries.firstWhereOrNull((element) => element.value == json)?.key ??
      TenvioItemLocation.unknown;
}

/// Serializes a [TenvioItemLocation] for a request, omitting (`null`) the [TenvioItemLocation.unknown] fallback.
String? _tenvioItemLocationToWire(TenvioItemLocation? value) =>
    value == null || value == TenvioItemLocation.unknown ? null : value.toJson();
