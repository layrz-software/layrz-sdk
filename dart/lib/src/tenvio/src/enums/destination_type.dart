part of '../../tenvio.dart';

/// The kind of destination of an order or package.
///
/// Each value is serialized to JSON as an uppercase string. Use [toJson] and [fromJson] to convert between enum and
/// wire format.
/// [fromJson] returns `null` when the value is not recognized.
@JsonEnum(alwaysCreate: true)
enum TenvioDestinationType {
  /// [warehouse] refers a destination that is a warehouse.
  /// Layrz API Reference: `TENVIO_WAREHOUSE`
  @JsonValue('TENVIO_WAREHOUSE')
  warehouse,

  /// [user] refers a destination that is a registered Tenvio user.
  /// Layrz API Reference: `TENVIO_USER`
  @JsonValue('TENVIO_USER')
  user,

  /// [unregisteredUser] refers a destination that is an unregistered user (address only).
  /// Layrz API Reference: `UNREGISTERED_USER`
  @JsonValue('UNREGISTERED_USER')
  unregisteredUser,
  ;

  /// Returns the JSON representation of this value.
  @override
  String toString() => toJson();

  /// Converts this value to its wire JSON string.
  String toJson() => _$TenvioDestinationTypeEnumMap[this]!;

  /// Converts a JSON string to a [TenvioDestinationType], returns `null` when it is not recognized.
  static TenvioDestinationType? fromJson(String json) =>
      _$TenvioDestinationTypeEnumMap.entries.firstWhereOrNull((element) => element.value == json)?.key;

  /// The icon that represents this value.
  IconData get icon {
    switch (this) {
      case TenvioDestinationType.warehouse:
        return MdiIcons.warehouse;
      case TenvioDestinationType.user:
        return MdiIcons.account;
      case TenvioDestinationType.unregisteredUser:
        return MdiIcons.accountQuestion;
    }
  }

  /// The color that represents this value.
  Color get color {
    switch (this) {
      case TenvioDestinationType.warehouse:
        return const Color(0xFF03A9F4); // lightBlue
      case TenvioDestinationType.user:
        return const Color(0xFF009688); // teal
      case TenvioDestinationType.unregisteredUser:
        return const Color(0xFF9C27B0); // purple
    }
  }
}

/// Decodes a nullable [TenvioDestinationType] for the models: a missing or unrecognized value is `null`.
TenvioDestinationType? _tenvioDestinationTypeFromJson(String? value) =>
    value == null ? null : TenvioDestinationType.fromJson(value);
