part of '../tenvio.dart';

/// Immutable summary of the dispatch guides of a driver in one warehouse (backend type `TenvioHomeDriverItem`).
@freezed
abstract class TenvioHomeDriverItem with _$TenvioHomeDriverItem {
  /// Private constructor used by the code generator.
  const TenvioHomeDriverItem._();

  /// Constructs an immutable [TenvioHomeDriverItem].
  const factory TenvioHomeDriverItem({
    /// [warehouseId] is the identifier of the warehouse.
    String? warehouseId,

    /// [warehouse] is the warehouse.
    @JsonKey(fromJson: _tenvioWarehouseFromJson) Asset? warehouse,

    /// [dispatchGuides] is the summary of the dispatch guides in the warehouse.
    @Default([]) List<TenvioHomeDispatchGuideItem> dispatchGuides,
  }) = _TenvioHomeDriverItem;

  /// Deserializes a [TenvioHomeDriverItem] from a JSON map.
  factory TenvioHomeDriverItem.fromJson(Map<String, dynamic> json) => _$TenvioHomeDriverItemFromJson(json);
}

/// Immutable summary of one dispatch guide of a driver (backend type `TenvioHomeDispatchGuideItem`).
@freezed
abstract class TenvioHomeDispatchGuideItem with _$TenvioHomeDispatchGuideItem {
  /// Private constructor used by the code generator.
  const TenvioHomeDispatchGuideItem._();

  /// Constructs an immutable [TenvioHomeDispatchGuideItem].
  const factory TenvioHomeDispatchGuideItem({
    /// [containsHighPriority] indicates if the dispatch guide has high priority packages.
    @Default(false) bool containsHighPriority,

    /// [packagesCount] is the number of packages to deliver.
    int? packagesCount,

    /// [destinationsCount] is the number of destinations.
    int? destinationsCount,

    /// [updatedAt] is the date and time of the last update.
    @TimestampOrNullConverter() DateTime? updatedAt,

    /// [dispatchGuideId] is the identifier of the dispatch guide.
    String? dispatchGuideId,
  }) = _TenvioHomeDispatchGuideItem;

  /// Deserializes a [TenvioHomeDispatchGuideItem] from a JSON map.
  factory TenvioHomeDispatchGuideItem.fromJson(Map<String, dynamic> json) =>
      _$TenvioHomeDispatchGuideItemFromJson(json);
}
