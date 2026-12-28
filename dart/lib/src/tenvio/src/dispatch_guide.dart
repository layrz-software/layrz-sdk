part of '../tenvio.dart';

/// Immutable dispatch guide of Tenvio: the group of packages that a driver takes from a warehouse to their
/// destinations.
///
/// Use [TenvioDispatchGuideInput] to edit a draft guide.
@freezed
abstract class TenvioDispatchGuide with _$TenvioDispatchGuide {
  /// Private constructor used by the code generator.
  const TenvioDispatchGuide._();

  /// Constructs an immutable [TenvioDispatchGuide].
  const factory TenvioDispatchGuide({
    /// [id] is the unique identifier of the dispatch guide.
    required String id,

    /// [ownerId] is the identifier of the owner of the dispatch guide.
    String? ownerId,

    /// [status] is the status of the dispatch guide.
    @JsonKey(unknownEnumValue: TenvioDispatchGuideStatus.unknown) required TenvioDispatchGuideStatus status,

    /// [qrCode] is the QR code of the dispatch guide.
    String? qrCode,

    /// [warehouse] is the warehouse where the dispatch guide was created.
    @JsonKey(fromJson: _tenvioWarehouseFromJson) Asset? warehouse,

    /// [warehouseId] is the identifier of the warehouse where the dispatch guide was created.
    String? warehouseId,

    /// [driver] is the driver assigned to the dispatch guide.
    TenvioDriver? driver,

    /// [driverId] is the identifier of the driver assigned to the dispatch guide.
    String? driverId,

    /// [loader] is the user assigned to load the dispatch guide.
    User? loader,

    /// [loaderId] is the identifier of the user assigned to load the dispatch guide.
    String? loaderId,

    /// [packages] are the packages of the dispatch guide.
    @Default([]) List<TenvioPackage> packages,

    /// [packagesIds] are the identifiers of the packages of the dispatch guide.
    @Default([]) List<String> packagesIds,

    /// [hasRoute] indicates if the dispatch guide has a hardcoded route.
    @Default(false) bool hasRoute,

    /// [route] is the hardcoded route: the identifiers of the packages, ordered by the delivery sequence.
    @Default([]) List<String> route,

    /// [createdAt] is the date when the dispatch guide was created.
    @TimestampConverter() required DateTime createdAt,

    /// [updatedAt] is the date when the dispatch guide was last updated.
    @TimestampConverter() required DateTime updatedAt,
  }) = _TenvioDispatchGuide;

  /// Deserializes a [TenvioDispatchGuide] from a JSON map.
  factory TenvioDispatchGuide.fromJson(Map<String, dynamic> json) => _$TenvioDispatchGuideFromJson(json);

  /// The human readable label of the dispatch guide: its [id] in base 36, padded to six characters.
  String get label => LayrzNumber.toSystem(int.parse(id)).padLeft(6, '0');

  // coverage:ignore-start
  /// GraphQL fragment with the fields shared by every [TenvioDispatchGuide] selection.
  ///
  /// Selects the guide, its warehouse, driver and loader (id and name) and its packages ([TenvioPackage.fragment]).
  static GqlFragment get fragment => GqlFragment(
    name: 'tenvioDispatchGuideFragment',
    onType: 'TenvioDispatchGuide',
    fields: [
      GqlField(name: 'id'),
      GqlField(name: 'ownerId'),
      GqlField(name: 'status'),
      GqlField(name: 'qrCode'),
      GqlField(name: 'hasRoute'),
      GqlField(name: 'route'),
      GqlField(name: 'createdAt'),
      GqlField(name: 'updatedAt'),
      GqlField(name: 'warehouseId'),
      GqlField(name: 'warehouse')
        ..add(GqlField(name: 'id'))
        ..add(GqlField(name: 'name')),
      GqlField(name: 'driverId'),
      GqlField(name: 'driver')
        ..add(GqlField(name: 'id'))
        ..add(GqlField(name: 'name')),
      GqlField(name: 'loaderId'),
      GqlField(name: 'loader')
        ..add(GqlField(name: 'id'))
        ..add(GqlField(name: 'name')),
      GqlField(name: 'packagesIds'),
      GqlField(name: 'packages', fragment: TenvioPackage.fragment),
    ],
  );
  // coverage:ignore-end

  // coverage:ignore-start
  /// Fetches the dispatch guides of the app [appId].
  ///
  /// Returns the list of dispatch guides, or an empty list on any error ([onResponse] receives the status).
  static Future<List<TenvioDispatchGuide>> fetchAll({
    /// The API token for authentication. Obtain via the `login` mutation on the GraphQL API.
    required String apiToken,

    /// The Layrz GraphQL API endpoint (e.g., `https://api.example.com/graphql`).
    required Uri uri,

    /// The identifier of the registered app.
    required String appId,

    /// Optional callback invoked with the [ApiStatus] of the response when the status is not ok.
    void Function(ApiStatus status)? onResponse,
  }) {
    return _tenvioQueryList<TenvioDispatchGuide>(
      logTag: 'TenvioDispatchGuide/fetchAll',
      operation: 'tenvioDispatchGuides',
      uri: uri,
      apiToken: apiToken,
      variables: [_tenvioAppIdVariable(appId), _tenvioIdVariable('id', null, isRequired: false)],
      result: GqlField(name: 'result', fragment: fragment),
      fromJson: TenvioDispatchGuide.fromJson,
      onResponse: onResponse,
    );
  }
  // coverage:ignore-end

  // coverage:ignore-start
  /// Fetches a single dispatch guide of the app [appId] by [id].
  ///
  /// Returns the dispatch guide, or `null` when it does not exist or on any error ([onResponse] receives the status).
  static Future<TenvioDispatchGuide?> fetch({
    /// The identifier of the dispatch guide to fetch.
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
    return _tenvioQueryFirst<TenvioDispatchGuide>(
      logTag: 'TenvioDispatchGuide/fetch',
      operation: 'tenvioDispatchGuides',
      uri: uri,
      apiToken: apiToken,
      variables: [_tenvioAppIdVariable(appId), _tenvioIdVariable('id', id, isRequired: false)],
      result: GqlField(name: 'result', fragment: fragment),
      fromJson: TenvioDispatchGuide.fromJson,
      onResponse: onResponse,
    );
  }
  // coverage:ignore-end

  // coverage:ignore-start
  /// Creates an empty draft dispatch guide in the warehouse [warehouseId] (`initializeTenvioDispatchGuide`).
  ///
  /// Returns a [StandardResponse] tuple of `(ApiStatus, errors, TenvioDispatchGuide?)`: on any non-ok status the
  /// result is `null` ([onResponse] receives the status).
  static Future<StandardResponse<TenvioDispatchGuide>> initialize({
    /// The identifier of the warehouse where the dispatch guide is created.
    required String warehouseId,

    /// The API token for authentication. Obtain via the `login` mutation on the GraphQL API.
    required String apiToken,

    /// The Layrz GraphQL API endpoint (e.g., `https://api.example.com/graphql`).
    required Uri uri,

    /// The identifier of the registered app.
    required String appId,

    /// Optional callback invoked with the [ApiStatus] of the response when the status is not ok.
    void Function(ApiStatus status)? onResponse,
  }) {
    return _tenvioGuideAction(
      logTag: 'TenvioDispatchGuide/initialize',
      operation: 'initializeTenvioDispatchGuide',
      uri: uri,
      apiToken: apiToken,
      variables: [_tenvioAppIdVariable(appId), _tenvioIdVariable('warehouseId', warehouseId)],
      onResponse: onResponse,
    );
  }
  // coverage:ignore-end

  // coverage:ignore-start
  /// Starts the loading of the dispatch guide [guideId] (`startLoadingTenvioDispatchGuide`).
  ///
  /// Returns a [StandardResponse] tuple of `(ApiStatus, errors, TenvioDispatchGuide?)`: on any non-ok status the
  /// result is `null` ([onResponse] receives the status).
  static Future<StandardResponse<TenvioDispatchGuide>> startLoading({
    /// The identifier of the dispatch guide to start loading.
    required String guideId,

    /// The API token for authentication. Obtain via the `login` mutation on the GraphQL API.
    required String apiToken,

    /// The Layrz GraphQL API endpoint (e.g., `https://api.example.com/graphql`).
    required Uri uri,

    /// The identifier of the registered app.
    required String appId,

    /// Optional callback invoked with the [ApiStatus] of the response when the status is not ok.
    void Function(ApiStatus status)? onResponse,
  }) {
    return _tenvioGuideAction(
      logTag: 'TenvioDispatchGuide/startLoading',
      operation: 'startLoadingTenvioDispatchGuide',
      uri: uri,
      apiToken: apiToken,
      variables: [_tenvioAppIdVariable(appId), _tenvioIdVariable('guideId', guideId)],
      onResponse: onResponse,
    );
  }
  // coverage:ignore-end

  // coverage:ignore-start
  /// Loads the package [packageId] into the dispatch guide [guideId] (`loadTenvioPackage`).
  ///
  /// Returns a [StandardResponse] tuple of `(ApiStatus, errors, TenvioDispatchGuide?)`: on any non-ok status the
  /// result is `null` ([onResponse] receives the status).
  static Future<StandardResponse<TenvioDispatchGuide>> load({
    /// The identifier of the dispatch guide to load the package into.
    required String guideId,

    /// The identifier of the package to load.
    required String packageId,

    /// The API token for authentication. Obtain via the `login` mutation on the GraphQL API.
    required String apiToken,

    /// The Layrz GraphQL API endpoint (e.g., `https://api.example.com/graphql`).
    required Uri uri,

    /// The identifier of the registered app.
    required String appId,

    /// The photos (base64 encoded images) to attach to the package. The backend requires the argument, so an empty list
    /// is always sent when there are none.
    List<String> photos = const [],

    /// Optional callback invoked with the [ApiStatus] of the response when the status is not ok.
    void Function(ApiStatus status)? onResponse,
  }) {
    return _tenvioGuideAction(
      logTag: 'TenvioDispatchGuide/load',
      operation: 'loadTenvioPackage',
      uri: uri,
      apiToken: apiToken,
      variables: [
        _tenvioAppIdVariable(appId),
        _tenvioIdVariable('guideId', guideId),
        _tenvioIdVariable('packageId', packageId),
        GqlVariable(
          name: 'photos',
          type: GqlVariableType.list(of: GqlVariableType.string),
          value: photos,
        ),
      ],
      onResponse: onResponse,
    );
  }
  // coverage:ignore-end

  // coverage:ignore-start
  /// Starts the validation (check) of the dispatch guide [guideId] (`startValidationOfTenvioDispatchGuide`).
  ///
  /// Returns a [StandardResponse] tuple of `(ApiStatus, errors, TenvioDispatchGuide?)`: on any non-ok status the
  /// result is `null` ([onResponse] receives the status).
  static Future<StandardResponse<TenvioDispatchGuide>> startValidation({
    /// The identifier of the dispatch guide to validate.
    required String guideId,

    /// The API token for authentication. Obtain via the `login` mutation on the GraphQL API.
    required String apiToken,

    /// The Layrz GraphQL API endpoint (e.g., `https://api.example.com/graphql`).
    required Uri uri,

    /// The identifier of the registered app.
    required String appId,

    /// Optional callback invoked with the [ApiStatus] of the response when the status is not ok.
    void Function(ApiStatus status)? onResponse,
  }) {
    return _tenvioGuideAction(
      logTag: 'TenvioDispatchGuide/startValidation',
      operation: 'startValidationOfTenvioDispatchGuide',
      uri: uri,
      apiToken: apiToken,
      variables: [_tenvioAppIdVariable(appId), _tenvioIdVariable('guideId', guideId)],
      onResponse: onResponse,
    );
  }
  // coverage:ignore-end

  // coverage:ignore-start
  /// Generates the label of the dispatch guide [dispatchGuideId] (`generateTenvioDispatchGuideLabel`).
  ///
  /// Returns the label as a base64 encoded PNG image, or `null` on any error ([onResponse] receives the status).
  static Future<String?> generateLabel({
    /// The identifier of the dispatch guide to generate the label for.
    required String dispatchGuideId,

    /// The API token for authentication. Obtain via the `login` mutation on the GraphQL API.
    required String apiToken,

    /// The Layrz GraphQL API endpoint (e.g., `https://api.example.com/graphql`).
    required Uri uri,

    /// The identifier of the registered app.
    required String appId,

    /// The desired format of the label, defaults to [LabelFormat.standard].
    LabelFormat format = LabelFormat.standard,

    /// Optional callback invoked with the [ApiStatus] of the response when the status is not ok.
    void Function(ApiStatus status)? onResponse,
  }) {
    return _tenvioGenerateLabel(
      logTag: 'TenvioDispatchGuide/generateLabel',
      operation: 'generateTenvioDispatchGuideLabel',
      uri: uri,
      apiToken: apiToken,
      appId: appId,
      idName: 'dispatchGuideId',
      idValue: dispatchGuideId,
      format: format,
      onResponse: onResponse,
    );
  }
  // coverage:ignore-end
}

// coverage:ignore-start
/// Runs a dispatch guide mutation that answers the [TenvioDispatchGuide.fragment] selection.
Future<StandardResponse<TenvioDispatchGuide>> _tenvioGuideAction({
  required String logTag,
  required String operation,
  required Uri uri,
  required String apiToken,
  required List<GqlVariable> variables,
  void Function(ApiStatus status)? onResponse,
}) {
  return _tenvioMutateEntity<TenvioDispatchGuide>(
    logTag: logTag,
    operation: operation,
    uri: uri,
    apiToken: apiToken,
    variables: variables,
    result: GqlField(name: 'result', fragment: TenvioDispatchGuide.fragment),
    fromJson: TenvioDispatchGuide.fromJson,
    onResponse: onResponse,
  );
}
// coverage:ignore-end
