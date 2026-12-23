part of '../../tenvio.dart';

/// The status of a [TenvioPackage].
///
/// If deserialization encounters an unknown value, it defaults to [unknown].
///
/// Each value is serialized to JSON as an uppercase string. Use [toJson] and [fromJson] to convert between enum and
/// wire format.
///
/// The [unknown] value is only a decoding fallback, it is never sent to the API: the `*Input` models omit it.
@JsonEnum(alwaysCreate: true)
enum TenvioPackageStatus {
  /// [pending] refers that the package was created but not processed yet.
  /// Layrz API Reference: `PENDING`
  @JsonValue('PENDING')
  pending,

  /// [packaging] refers that the package is being packed.
  /// Layrz API Reference: `PACKAGING`
  @JsonValue('PACKAGING')
  packaging,

  /// [closed] refers that the package is closed and ready to be shipped.
  /// Layrz API Reference: `CLOSED`
  @JsonValue('CLOSED')
  closed,

  /// [loading] refers that the package is being loaded to the dispatch guide.
  /// Layrz API Reference: `LOADING`
  @JsonValue('LOADING')
  loading,

  /// [waitingCheck] refers that the package was assigned to a dispatch guide and waits to be checked.
  /// Layrz API Reference: `WAITING_CHECK`
  @JsonValue('WAITING_CHECK')
  waitingCheck,

  /// [waitingDeparture] refers that the package was loaded and waits for departure.
  /// Layrz API Reference: `WAITING_DEPARTURE`
  @JsonValue('WAITING_DEPARTURE')
  waitingDeparture,

  /// [transit] refers that the package is in transit.
  /// Layrz API Reference: `IN_TRANSIT`
  @JsonValue('IN_TRANSIT')
  transit,

  /// [arrivingSoon] refers that the package is arriving soon.
  /// Layrz API Reference: `ARRIVING_SOON`
  @JsonValue('ARRIVING_SOON')
  arrivingSoon,

  /// [delivered] refers that the package was delivered.
  /// Layrz API Reference: `DELIVERED`
  @JsonValue('DELIVERED')
  delivered,

  /// [dropoffFailed] refers that the package delivery failed.
  /// Layrz API Reference: `DROP_OFF_FAILED`
  @JsonValue('DROP_OFF_FAILED')
  dropoffFailed,

  /// [returned] refers that the package was returned: the delivery failed, the customer rejected it or an internal reason prevents the delivery.
  /// Layrz API Reference: `RETURNED`
  @JsonValue('RETURNED')
  returned,

  /// [unknown] is the fallback used when an unrecognized value is received.
  @JsonValue('UNKNOWN')
  unknown,
  ;

  /// Returns the JSON representation of this value.
  @override
  String toString() => toJson();

  /// Converts this value to its wire JSON string, `UNKNOWN` for [unknown].
  String toJson() => _$TenvioPackageStatusEnumMap[this] ?? 'UNKNOWN';

  /// Converts a JSON string to a [TenvioPackageStatus], returns [unknown] when it is not recognized.
  static TenvioPackageStatus fromJson(String json) =>
      _$TenvioPackageStatusEnumMap.entries.firstWhereOrNull((element) => element.value == json)?.key ??
      TenvioPackageStatus.unknown;

  /// The color that represents this value.
  Color get color {
    switch (this) {
      case TenvioPackageStatus.pending:
        return const Color(0xFF9E9E9E); // grey
      case TenvioPackageStatus.packaging:
        return const Color(0xFFFF9800); // orange
      case TenvioPackageStatus.closed:
        return const Color(0xFFFF9800); // orange
      case TenvioPackageStatus.loading:
        return const Color(0xFF2196F3); // blue
      case TenvioPackageStatus.waitingCheck:
        return const Color(0xFF2196F3); // blue
      case TenvioPackageStatus.waitingDeparture:
        return const Color(0xFF2196F3); // blue
      case TenvioPackageStatus.transit:
        return const Color(0xFF9C27B0); // purple
      case TenvioPackageStatus.arrivingSoon:
        return const Color(0xFF9C27B0); // purple
      case TenvioPackageStatus.delivered:
        return const Color(0xFF4CAF50); // green
      case TenvioPackageStatus.dropoffFailed:
        return const Color(0xFFF44336); // red
      case TenvioPackageStatus.returned:
        return const Color(0xFFF44336); // red
      case TenvioPackageStatus.unknown:
        return const Color(0xFF9E9E9E); // grey
    }
  }
}
