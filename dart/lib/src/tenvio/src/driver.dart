part of '../tenvio.dart';

/// Immutable driver of Tenvio, the person (and device) that delivers the packages.
///
/// Use [TenvioDriverInput] to create or update a driver.
@freezed
abstract class TenvioDriver with _$TenvioDriver {
  /// Private constructor used by the code generator.
  const TenvioDriver._();

  /// Constructs an immutable [TenvioDriver].
  const factory TenvioDriver({
    /// [id] is the unique identifier of the driver.
    required String id,

    /// [name] is the name of the driver.
    String? name,

    /// [email] is the email of the driver.
    String? email,

    /// [username] is the username of the driver. It is used to log in and it is the ident of the device.
    String? username,

    /// [createdAt] is the date and time when the driver was created.
    @TimestampOrNullConverter() DateTime? createdAt,

    /// [updatedAt] is the date and time when the driver was last updated.
    @TimestampOrNullConverter() DateTime? updatedAt,

    /// [telemetry] is the last message received from the driver's device.
    DeviceTelemetry? telemetry,

    /// [maskedDeviceId] is the masked identifier of the device of the driver.
    String? maskedDeviceId,

    /// [app] is the app that the driver is linked to.
    RegisteredApp? app,

    /// [mqttToken] is the token to subscribe to the realtime topic of the driver.
    String? mqttToken,

    /// [token] is the API token of the driver.
    Token? token,

    /// [originalId] is the original identifier of the driver.
    String? originalId,
  }) = _TenvioDriver;

  /// Deserializes a [TenvioDriver] from a JSON map.
  factory TenvioDriver.fromJson(Map<String, dynamic> json) => _$TenvioDriverFromJson(json);

  // coverage:ignore-start
  /// GraphQL fragment with the fields shared by every [TenvioDriver] selection.
  ///
  /// Selects `id`, `name`, `email`, `username`, `createdAt` and `updatedAt`. The callers that need the telemetry, the
  /// tokens or the app add the fields.
  static GqlFragment get fragment => GqlFragment(
    name: 'tenvioDriverFragment',
    onType: 'TenvioDriver',
    fields: [
      GqlField(name: 'id'),
      GqlField(name: 'name'),
      GqlField(name: 'email'),
      GqlField(name: 'username'),
      GqlField(name: 'createdAt'),
      GqlField(name: 'updatedAt'),
    ],
  );
  // coverage:ignore-end

  // coverage:ignore-start
  /// Fetches every driver of the app [appId].
  ///
  /// Returns the list of drivers, or an empty list on any error ([onResponse] receives the status).
  static Future<List<TenvioDriver>> fetchAll({
    /// The API token for authentication. Obtain via the `login` mutation on the GraphQL API.
    required String apiToken,

    /// The Layrz GraphQL API endpoint (e.g., `https://api.example.com/graphql`).
    required Uri uri,

    /// The identifier of the registered app.
    required String appId,

    /// Optional callback invoked with the [ApiStatus] of the response when the status is not ok.
    void Function(ApiStatus status)? onResponse,
  }) {
    return _tenvioQueryList<TenvioDriver>(
      logTag: 'TenvioDriver/fetchAll',
      operation: 'tenvioDrivers',
      uri: uri,
      apiToken: apiToken,
      variables: [_tenvioAppIdVariable(appId), _tenvioIdVariable('id', null, isRequired: false)],
      result: GqlField(name: 'result', fragment: fragment),
      fromJson: TenvioDriver.fromJson,
      onResponse: onResponse,
    );
  }
  // coverage:ignore-end

  // coverage:ignore-start
  /// Fetches a single driver of the app [appId] by [id].
  ///
  /// Returns the driver, or `null` when it does not exist or on any error ([onResponse] receives the status).
  static Future<TenvioDriver?> fetch({
    /// The identifier of the driver to fetch.
    required String id,

    /// The API token for authentication. Obtain via the `login` mutation on the GraphQL API.
    required String apiToken,

    /// The Layrz GraphQL API endpoint (e.g., `https://api.example.com/graphql`).
    required Uri uri,

    /// The identifier of the registered app.
    required String appId,

    /// Optional callback invoked with the [ApiStatus] of the response when the status is not ok.
    void Function(ApiStatus status)? onResponse,
  }) {
    return _tenvioQueryFirst<TenvioDriver>(
      logTag: 'TenvioDriver/fetch',
      operation: 'tenvioDrivers',
      uri: uri,
      apiToken: apiToken,
      variables: [_tenvioAppIdVariable(appId), _tenvioIdVariable('id', id, isRequired: false)],
      result: GqlField(name: 'result', fragment: fragment),
      fromJson: TenvioDriver.fromJson,
      onResponse: onResponse,
    );
  }
  // coverage:ignore-end

  // coverage:ignore-start
  /// Deletes the drivers identified by [ids] (`deleteTenvioDrivers`). The operation has no `result`.
  ///
  /// Returns `true` when the server reports success, `false` otherwise ([onResponse] receives the status).
  static Future<bool> deleteMultiple({
    /// The identifiers of the drivers to delete.
    required List<String> ids,

    /// The API token for authentication. Obtain via the `login` mutation on the GraphQL API.
    required String apiToken,

    /// The Layrz GraphQL API endpoint (e.g., `https://api.example.com/graphql`).
    required Uri uri,

    /// The identifier of the registered app.
    required String appId,

    /// Optional callback invoked with the [ApiStatus] of the response when the status is not ok.
    void Function(ApiStatus status)? onResponse,
  }) {
    return _tenvioDelete(
      logTag: 'TenvioDriver/deleteMultiple',
      operation: 'deleteTenvioDrivers',
      uri: uri,
      apiToken: apiToken,
      appId: appId,
      ids: ids,
      onResponse: onResponse,
    );
  }
  // coverage:ignore-end
}

/// Mutable input data for creating or updating a [TenvioDriver].
///
/// It is serialized as the `TenvioDriverInput` GraphQL input type. When [id] is `null`, [save] creates a new driver;
/// otherwise it updates the existing one.
@unfreezed
abstract class TenvioDriverInput with _$TenvioDriverInput {
  /// Private constructor used by the code generator.
  TenvioDriverInput._();

  /// Constructs a mutable [TenvioDriverInput].
  factory TenvioDriverInput({
    /// [id] is the unique identifier of the driver, or `null` when creating a new one.
    String? id,

    /// [name] is the name of the driver. Defaults to an empty string.
    @Default('') String name,

    /// [email] is the email of the driver. Defaults to an empty string.
    @Default('') String email,

    /// [username] is the username of the driver. Defaults to an empty string.
    @Default('') String username,
  }) = _TenvioDriverInput;

  /// Deserializes a [TenvioDriverInput] from a JSON map.
  factory TenvioDriverInput.fromJson(Map<String, dynamic> json) => _$TenvioDriverInputFromJson(json);

  // coverage:ignore-start
  /// Creates (`addTenvioDriver`) or updates (`editTenvioDriver`) this driver in the app [appId].
  ///
  /// Returns a [StandardResponse] tuple of `(ApiStatus, errors, TenvioDriver?)`: on any non-ok status the result is
  /// `null` ([onResponse] receives the status).
  Future<StandardResponse<TenvioDriver>> save({
    /// The API token for authentication. Obtain via the `login` mutation on the GraphQL API.
    required String apiToken,

    /// The Layrz GraphQL API endpoint (e.g., `https://api.example.com/graphql`).
    required Uri uri,

    /// The identifier of the registered app.
    required String appId,

    /// Optional callback invoked with the [ApiStatus] of the response when the status is not ok.
    void Function(ApiStatus status)? onResponse,
  }) {
    return _tenvioMutateEntity<TenvioDriver>(
      logTag: 'TenvioDriverInput/save',
      operation: id == null ? 'addTenvioDriver' : 'editTenvioDriver',
      uri: uri,
      apiToken: apiToken,
      variables: [
        _tenvioAppIdVariable(appId),
        _tenvioDataVariable(inputType: 'TenvioDriverInput', value: toJson()),
      ],
      result: GqlField(name: 'result', fragment: TenvioDriver.fragment),
      fromJson: TenvioDriver.fromJson,
      onResponse: onResponse,
    );
  }
  // coverage:ignore-end
}
