part of '../tenvio.dart';

/// Immutable public tracking information of a package (backend type `TrackedTenvioPackage`).
///
/// It is what a customer sees when tracking a package by its tracking number, see [TenvioPackage.track] and
/// [TenvioPackage.fetchReceiving].
@freezed
abstract class TrackedTenvioPackage with _$TrackedTenvioPackage {
  /// Private constructor used by the code generator.
  const TrackedTenvioPackage._();

  /// Constructs an immutable [TrackedTenvioPackage].
  const factory TrackedTenvioPackage({
    /// [id] is the unique identifier of the package.
    String? id,

    /// [trackingId] is the tracking number of the package.
    required String trackingId,

    /// [status] is the status of the package.
    @JsonKey(unknownEnumValue: TenvioPackageStatus.unknown) required TenvioPackageStatus status,

    /// [driverName] is the name of the driver handling the package. Only available when the [status] is
    /// [TenvioPackageStatus.arrivingSoon].
    String? driverName,

    /// [latitude] is the latitude of the package, based on the driver's location. Only available when the [status] is
    /// [TenvioPackageStatus.arrivingSoon].
    double? latitude,

    /// [longitude] is the longitude of the package, based on the driver's location. Only available when the [status]
    /// is [TenvioPackageStatus.arrivingSoon].
    double? longitude,

    /// [destinationLatitude] is the latitude of the destination of the package.
    double? destinationLatitude,

    /// [destinationLongitude] is the longitude of the destination of the package.
    double? destinationLongitude,

    /// [history] is the history of the package.
    @Default([]) List<TenvioPackageHistory> history,

    /// [updatedAt] is the date when the package was last updated.
    @TimestampConverter() required DateTime updatedAt,
  }) = _TrackedTenvioPackage;

  /// Deserializes a [TrackedTenvioPackage] from a JSON map.
  factory TrackedTenvioPackage.fromJson(Map<String, dynamic> json) => _$TrackedTenvioPackageFromJson(json);

  // coverage:ignore-start
  /// GraphQL fragment with every field of the backend `TrackedTenvioPackage` type, with the public history entries
  /// ([TenvioPackageHistory.fragment]).
  static GqlFragment get fragment => GqlFragment(
    name: 'trackedTenvioPackageFragment',
    onType: 'TrackedTenvioPackage',
    fields: [
      GqlField(name: 'id'),
      GqlField(name: 'trackingId'),
      GqlField(name: 'status'),
      GqlField(name: 'driverName'),
      GqlField(name: 'latitude'),
      GqlField(name: 'longitude'),
      GqlField(name: 'destinationLatitude'),
      GqlField(name: 'destinationLongitude'),
      GqlField(name: 'updatedAt'),
      GqlField(name: 'history', fragment: TenvioPackageHistory.fragment),
    ],
  );
  // coverage:ignore-end
}
