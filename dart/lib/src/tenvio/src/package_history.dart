part of '../tenvio.dart';

/// Immutable entry of the history of a [TenvioPackage] (backend type `PackageHistory`).
@freezed
abstract class TenvioPackageHistory with _$TenvioPackageHistory {
  /// Private constructor used by the code generator.
  const TenvioPackageHistory._();

  /// Constructs an immutable [TenvioPackageHistory].
  const factory TenvioPackageHistory({
    /// [status] is the status of the package after the change.
    @JsonKey(unknownEnumValue: TenvioPackageStatus.unknown) required TenvioPackageStatus status,

    /// [latitude] is the latitude of the change, based on the driver's location.
    double? latitude,

    /// [longitude] is the longitude of the change, based on the driver's location.
    double? longitude,

    /// [updatedAt] is the date when the change was made.
    @TimestampConverter() required DateTime updatedAt,

    /// [madeBy] is the user that made the change.
    User? madeBy,

    /// [madeById] is the identifier of the user that made the change.
    String? madeById,

    /// [images] are the images related to the change.
    List<String>? images,
  }) = _TenvioPackageHistory;

  /// Deserializes a [TenvioPackageHistory] from a JSON map.
  factory TenvioPackageHistory.fromJson(Map<String, dynamic> json) => _$TenvioPackageHistoryFromJson(json);

  // coverage:ignore-start
  /// GraphQL fragment with the public fields of a history entry: `status`, `latitude`, `longitude` and `updatedAt`.
  ///
  /// This is the selection used to track a package, see [detailedFragment] for the authenticated one.
  static GqlFragment get fragment => GqlFragment(
    name: 'tenvioPackageHistoryFragment',
    onType: 'PackageHistory',
    fields: [
      GqlField(name: 'status'),
      GqlField(name: 'latitude'),
      GqlField(name: 'longitude'),
      GqlField(name: 'updatedAt'),
    ],
  );
  // coverage:ignore-end

  // coverage:ignore-start
  /// GraphQL fragment with the fields of [fragment] plus `madeById`, `madeBy` (id, name and avatar) and `images`.
  static GqlFragment get detailedFragment => GqlFragment(
    name: 'tenvioPackageHistoryDetailedFragment',
    onType: 'PackageHistory',
    fields: [
      ...fragment.fields,
      GqlField(name: 'madeById'),
      GqlField(name: 'madeBy')
        ..add(GqlField(name: 'id'))
        ..add(GqlField(name: 'name'))
        ..add(GqlField(name: 'dynamicAvatar', fragment: Avatar.fragment)),
      GqlField(name: 'images'),
    ],
  );
  // coverage:ignore-end
}
