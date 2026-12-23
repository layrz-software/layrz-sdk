part of '../../tenvio.dart';

/// The stage of an order when its photos were taken, see [TenvioOrderPhotos].
///
/// Each value is serialized to JSON as an uppercase string. Use [toJson] and [fromJson] to convert between enum and
/// wire format.
/// [fromJson] returns `null` when the value is not recognized.
@JsonEnum(alwaysCreate: true)
enum TenvioOrderPhotoStatus {
  /// [processing] represents photos taken while the order was processing.
  /// Layrz API Reference: `PROCESSING`
  @JsonValue('PROCESSING')
  processing,

  /// [finished] represents photos taken when the order finished.
  /// Layrz API Reference: `FINISHED`
  @JsonValue('FINISHED')
  finished,

  /// [other] represents photos taken in any other stage.
  /// Layrz API Reference: `OTHER`
  @JsonValue('OTHER')
  other,
  ;

  /// Returns the JSON representation of this value.
  @override
  String toString() => toJson();

  /// Converts this value to its wire JSON string.
  String toJson() => _$TenvioOrderPhotoStatusEnumMap[this]!;

  /// Converts a JSON string to a [TenvioOrderPhotoStatus], returns `null` when it is not recognized.
  static TenvioOrderPhotoStatus? fromJson(String json) =>
      _$TenvioOrderPhotoStatusEnumMap.entries.firstWhereOrNull((element) => element.value == json)?.key;
}
