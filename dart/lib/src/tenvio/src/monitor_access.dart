part of '../tenvio.dart';

/// Immutable access of a user to the Tenvio monitors, for one registered app.
///
/// Use [TenvioMonitorAccessInput] to save it.
@freezed
abstract class TenvioMonitorAccess with _$TenvioMonitorAccess {
  /// Private constructor used by the code generator.
  const TenvioMonitorAccess._();

  /// Constructs an immutable [TenvioMonitorAccess].
  const factory TenvioMonitorAccess({
    /// [reception] indicates if the user can monitor the reception.
    @Default(false) bool reception,

    /// [warehouse] indicates if the user can monitor the warehouse.
    @Default(false) bool warehouse,

    /// [dispatch] indicates if the user can monitor the dispatch.
    @Default(false) bool dispatch,
  }) = _TenvioMonitorAccess;

  /// Deserializes a [TenvioMonitorAccess] from a JSON map.
  factory TenvioMonitorAccess.fromJson(Map<String, dynamic> json) => _$TenvioMonitorAccessFromJson(json);

  // coverage:ignore-start
  /// GraphQL fragment with every field of the backend `TenvioMonitorAccess` type.
  static GqlFragment get fragment => GqlFragment(
    name: 'tenvioMonitorAccessFragment',
    onType: 'TenvioMonitorAccess',
    fields: [
      GqlField(name: 'reception'),
      GqlField(name: 'warehouse'),
      GqlField(name: 'dispatch'),
    ],
  );
  // coverage:ignore-end

  // coverage:ignore-start
  /// Fetches the monitor access of the authenticated user for the app [appId].
  ///
  /// The backend answers `null` when the user has no configuration in the app, which is not an error.
  ///
  /// Returns the access, or `null` when there is none or on any error ([onResponse] receives the status).
  static Future<TenvioMonitorAccess?> fetch({
    /// The API token for authentication. Obtain via the `login` mutation on the GraphQL API.
    required String apiToken,

    /// The Layrz GraphQL API endpoint (e.g., `https://api.example.com/graphql`).
    required Uri uri,

    /// The identifier of the registered app.
    required String appId,

    /// Optional callback invoked with the [ApiStatus] of the response when the status is not ok.
    void Function(ApiStatus status)? onResponse,
  }) async {
    final (status, _, access) = await _tenvioPerform<TenvioMonitorAccess?>(
      isMutation: false,
      logTag: 'TenvioMonitorAccess/fetch',
      operation: 'tenvioMonitorAccess',
      uri: uri,
      apiToken: apiToken,
      variables: [_tenvioAppIdVariable(appId)],
      result: GqlField(name: 'result', fragment: fragment),
      decoder: (json) => json == null ? null : TenvioMonitorAccess.fromJson(Map<String, dynamic>.from(json as Map)),
      onResponse: onResponse,
    );
    return status == ApiStatus.ok ? access : null;
  }
  // coverage:ignore-end
}

/// Mutable input data to save the [TenvioMonitorAccess] of the authenticated user.
///
/// It is serialized as the `TenvioMonitorAccessInput` GraphQL input type.
@unfreezed
abstract class TenvioMonitorAccessInput with _$TenvioMonitorAccessInput {
  /// Private constructor used by the code generator.
  TenvioMonitorAccessInput._();

  /// Constructs a mutable [TenvioMonitorAccessInput].
  factory TenvioMonitorAccessInput({
    /// [reception] indicates if the user can monitor the reception. Defaults to `false`.
    @Default(false) bool reception,

    /// [warehouse] indicates if the user can monitor the warehouse. Defaults to `false`.
    @Default(false) bool warehouse,

    /// [dispatch] indicates if the user can monitor the dispatch. Defaults to `false`.
    @Default(false) bool dispatch,
  }) = _TenvioMonitorAccessInput;

  /// Deserializes a [TenvioMonitorAccessInput] from a JSON map.
  factory TenvioMonitorAccessInput.fromJson(Map<String, dynamic> json) => _$TenvioMonitorAccessInputFromJson(json);

  // coverage:ignore-start
  /// Saves this access for the app [appId] (`saveTenvioMonitorAccess`).
  ///
  /// Returns a [StandardResponse] tuple of `(ApiStatus, errors, TenvioMonitorAccess?)`: on any non-ok status the
  /// result is `null` ([onResponse] receives the status).
  Future<StandardResponse<TenvioMonitorAccess>> save({
    /// The API token for authentication. Obtain via the `login` mutation on the GraphQL API.
    required String apiToken,

    /// The Layrz GraphQL API endpoint (e.g., `https://api.example.com/graphql`).
    required Uri uri,

    /// The identifier of the registered app.
    required String appId,

    /// Optional callback invoked with the [ApiStatus] of the response when the status is not ok.
    void Function(ApiStatus status)? onResponse,
  }) {
    return _tenvioMutateEntity<TenvioMonitorAccess>(
      logTag: 'TenvioMonitorAccessInput/save',
      operation: 'saveTenvioMonitorAccess',
      uri: uri,
      apiToken: apiToken,
      variables: [
        _tenvioAppIdVariable(appId),
        _tenvioDataVariable(inputType: 'TenvioMonitorAccessInput', value: toJson()),
      ],
      result: GqlField(name: 'result', fragment: TenvioMonitorAccess.fragment),
      fromJson: TenvioMonitorAccess.fromJson,
      onResponse: onResponse,
    );
  }
  // coverage:ignore-end
}
