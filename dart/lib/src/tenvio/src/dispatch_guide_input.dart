part of '../tenvio.dart';

/// Mutable input data for editing a draft [TenvioDispatchGuide].
///
/// It is serialized as the `TenvioDispatchGuideInput` GraphQL input type, which has no `warehouseId` nor `status`: the
/// backend only edits draft guides created with [TenvioDispatchGuide.initialize]. By the SDK convention [id] is
/// nullable, but the backend requires it, so [save] answers `(ApiStatus.badRequest, null, null)` without sending
/// anything when it is `null`.
@unfreezed
abstract class TenvioDispatchGuideInput with _$TenvioDispatchGuideInput {
  /// Private constructor used by the code generator.
  TenvioDispatchGuideInput._();

  /// Constructs a mutable [TenvioDispatchGuideInput].
  factory TenvioDispatchGuideInput({
    /// [id] is the unique identifier of the dispatch guide. Required to [save].
    String? id,

    /// [driverId] is the identifier of the driver assigned to the dispatch guide.
    String? driverId,

    /// [loaderId] is the identifier of the user assigned to load the dispatch guide.
    String? loaderId,

    /// [hasRoute] indicates if the dispatch guide has a hardcoded route. Defaults to `false`.
    @Default(false) bool hasRoute,

    /// [route] is the hardcoded route: the identifiers of the packages, ordered by the delivery sequence. Defaults to an
    /// empty list.
    @Default([]) List<String> route,

    /// [packagesIds] are the identifiers of the packages of the dispatch guide. Defaults to an empty list.
    @Default([]) List<String> packagesIds,
  }) = _TenvioDispatchGuideInput;

  /// Deserializes a [TenvioDispatchGuideInput] from a JSON map.
  factory TenvioDispatchGuideInput.fromJson(Map<String, dynamic> json) => _$TenvioDispatchGuideInputFromJson(json);

  /// The human readable label of the dispatch guide, `null` when [id] is `null`.
  String? get label => id == null ? null : LayrzNumber.toSystem(int.parse(id!)).padLeft(6, '0');

  // coverage:ignore-start
  /// Saves this dispatch guide in the app [appId] (`editTenvioDispatchGuide`).
  ///
  /// When [shouldStart] is true the backend moves the guide out of the draft status.
  ///
  /// Returns a [StandardResponse] tuple of `(ApiStatus, errors, TenvioDispatchGuide?)`: on any non-ok status the
  /// result is `null` ([onResponse] receives the status).
  Future<StandardResponse<TenvioDispatchGuide>> save({
    /// The API token for authentication. Obtain via the `login` mutation on the GraphQL API.
    required String apiToken,

    /// The Layrz GraphQL API endpoint (e.g., `https://api.example.com/graphql`).
    required Uri uri,

    /// The identifier of the registered app.
    required String appId,

    /// Whether the dispatch guide must start after being saved.
    bool shouldStart = false,

    /// Optional callback invoked with the [ApiStatus] of the response when the status is not ok.
    void Function(ApiStatus status)? onResponse,
  }) async {
    if (id == null) {
      onResponse?.call(ApiStatus.badRequest);
      return (ApiStatus.badRequest, null, null);
    }

    return _tenvioGuideAction(
      logTag: 'TenvioDispatchGuideInput/save',
      operation: 'editTenvioDispatchGuide',
      uri: uri,
      apiToken: apiToken,
      variables: [
        _tenvioAppIdVariable(appId),
        _tenvioDataVariable(inputType: 'TenvioDispatchGuideInput', value: toJson()),
        GqlVariable(name: 'shouldStart', type: GqlVariableType.boolean, value: shouldStart),
      ],
      onResponse: onResponse,
    );
  }
  // coverage:ignore-end
}
