part of '../../tenvio.dart';

/// The status of a [TenvioOrder].
///
/// If deserialization encounters an unknown value, it defaults to [unknown].
///
/// Each value is serialized to JSON as an uppercase string. Use [toJson] and [fromJson] to convert between enum and
/// wire format.
///
/// The [unknown] value is only a decoding fallback, it is never sent to the API: the `*Input` models omit it.
@JsonEnum(alwaysCreate: true)
enum TenvioOrderStatus {
  /// [draft] refers that the order is a draft.
  /// Layrz API Reference: `DRAFT`
  @JsonValue('DRAFT')
  draft,

  /// [pending] refers that the order was created but not processed yet.
  /// Layrz API Reference: `PENDING`
  @JsonValue('PENDING')
  pending,

  /// [processing] refers that the order is being processed or packaged.
  /// Layrz API Reference: `PROCESSING`
  @JsonValue('PROCESSING')
  processing,

  /// [finished] refers that the order completed the packaging process.
  /// Layrz API Reference: `FINISHED`
  @JsonValue('FINISHED')
  finished,

  /// [unknown] is the fallback used when an unrecognized value is received.
  @JsonValue('UNKNOWN')
  unknown,
  ;

  /// Returns the JSON representation of this value.
  @override
  String toString() => toJson();

  /// Converts this value to its wire JSON string, `UNKNOWN` for [unknown].
  String toJson() => _$TenvioOrderStatusEnumMap[this] ?? 'UNKNOWN';

  /// Converts a JSON string to a [TenvioOrderStatus], returns [unknown] when it is not recognized.
  static TenvioOrderStatus fromJson(String json) =>
      _$TenvioOrderStatusEnumMap.entries.firstWhereOrNull((element) => element.value == json)?.key ??
      TenvioOrderStatus.unknown;

  /// The color that represents this value.
  Color get color {
    switch (this) {
      case TenvioOrderStatus.draft:
        return const Color(0xFF9E9E9E); // grey
      case TenvioOrderStatus.pending:
        return const Color(0xFFFF9800); // orange
      case TenvioOrderStatus.processing:
        return const Color(0xFF2196F3); // blue
      case TenvioOrderStatus.finished:
        return const Color(0xFF4CAF50); // green
      case TenvioOrderStatus.unknown:
        return const Color(0xFF9E9E9E); // grey
    }
  }
}

/// Serializes a [TenvioOrderStatus] for a request, omitting (`null`) the [TenvioOrderStatus.unknown] fallback.
String? _tenvioOrderStatusToWire(TenvioOrderStatus? value) =>
    value == null || value == TenvioOrderStatus.unknown ? null : value.toJson();
