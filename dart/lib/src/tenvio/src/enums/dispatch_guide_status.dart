part of '../../tenvio.dart';

/// The status of a [TenvioDispatchGuide].
///
/// If deserialization encounters an unknown value, it defaults to [unknown].
///
/// Each value is serialized to JSON as an uppercase string. Use [toJson] and [fromJson] to convert between enum and
/// wire format.
///
/// The [unknown] value is only a decoding fallback, it is never sent to the API: the `*Input` models omit it.
@JsonEnum(alwaysCreate: true)
enum TenvioDispatchGuideStatus {
  /// [draft] refers that the dispatch guide is a draft.
  /// Layrz API Reference: `DRAFT`
  @JsonValue('DRAFT')
  draft,

  /// [pending] refers that the dispatch guide was created but not processed yet; it cannot be edited in this stage.
  /// Layrz API Reference: `PENDING`
  @JsonValue('PENDING')
  pending,

  /// [waitingLoad] refers that the dispatch guide waits to be loaded by a packer.
  /// Layrz API Reference: `WAITING_LOAD`
  @JsonValue('WAITING_LOAD')
  waitingLoad,

  /// [loading] refers that the dispatch guide is being loaded by a packer.
  /// Layrz API Reference: `LOADING`
  @JsonValue('LOADING')
  loading,

  /// [waitingCheck] refers that the dispatch guide waits for a check by the assigned driver.
  /// Layrz API Reference: `WAITING_CHECK`
  @JsonValue('WAITING_CHECK')
  waitingCheck,

  /// [checking] refers that the dispatch guide is being checked by the assigned driver.
  /// Layrz API Reference: `CHECKING`
  @JsonValue('CHECKING')
  checking,

  /// [done] refers that the dispatch guide is done and ready to be dispatched.
  /// Layrz API Reference: `DONE`
  @JsonValue('DONE')
  done,

  /// [finished] refers that the dispatch guide is finished.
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
  String toJson() => _$TenvioDispatchGuideStatusEnumMap[this] ?? 'UNKNOWN';

  /// Converts a JSON string to a [TenvioDispatchGuideStatus], returns [unknown] when it is not recognized.
  static TenvioDispatchGuideStatus fromJson(String json) =>
      _$TenvioDispatchGuideStatusEnumMap.entries.firstWhereOrNull((element) => element.value == json)?.key ??
      TenvioDispatchGuideStatus.unknown;

  /// The color that represents this value.
  Color get color {
    switch (this) {
      case TenvioDispatchGuideStatus.draft:
        return const Color(0xFF9E9E9E); // grey
      case TenvioDispatchGuideStatus.pending:
        return const Color(0xFFF44336); // red
      case TenvioDispatchGuideStatus.waitingLoad:
        return const Color(0xFFFF9800); // orange
      case TenvioDispatchGuideStatus.loading:
        return const Color(0xFFFF9800); // orange
      case TenvioDispatchGuideStatus.waitingCheck:
        return const Color(0xFF2196F3); // blue
      case TenvioDispatchGuideStatus.checking:
        return const Color(0xFF2196F3); // blue
      case TenvioDispatchGuideStatus.done:
        return const Color(0xFF4CAF50); // green
      case TenvioDispatchGuideStatus.finished:
        return const Color(0xFF4CAF50); // green
      case TenvioDispatchGuideStatus.unknown:
        return const Color(0xFF9E9E9E); // grey
    }
  }
}
