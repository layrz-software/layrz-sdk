part of '../tenvio.dart';

/// Immutable optimized route of a dispatch guide (backend type `TenvioRoute`).
@freezed
abstract class TenvioRoute with _$TenvioRoute {
  /// Private constructor used by the code generator.
  const TenvioRoute._();

  /// Constructs an immutable [TenvioRoute].
  const factory TenvioRoute({
    /// [eta] is the estimated time of arrival of the route, in seconds.
    double? eta,

    /// [route] is the ordered list of the identifiers of the packages of the route.
    @Default([]) List<String> route,
  }) = _TenvioRoute;

  /// Deserializes a [TenvioRoute] from a JSON map.
  factory TenvioRoute.fromJson(Map<String, dynamic> json) => _$TenvioRouteFromJson(json);
}
