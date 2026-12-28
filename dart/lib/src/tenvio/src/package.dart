part of '../tenvio.dart';

/// Immutable package of Tenvio: a group of items of an order that are sent together.
///
/// A package has no input model, it is created by the packing workflow ([initialize], [loadItems] and [closeCurrent]).
@freezed
abstract class TenvioPackage with _$TenvioPackage {
  /// Private constructor used by the code generator.
  const TenvioPackage._();

  /// Constructs an immutable [TenvioPackage].
  const factory TenvioPackage({
    /// [id] is the unique identifier of the package.
    required String id,

    /// [trackingId] is the tracking number of the package.
    required String trackingId,

    /// [orderId] is the identifier of the order of the package.
    String? orderId,

    /// [order] is the order of the package.
    TenvioOrder? order,

    /// [warehouseId] is the identifier of the warehouse where the package is located.
    String? warehouseId,

    /// [warehouse] is the warehouse where the package is located.
    @JsonKey(fromJson: _tenvioWarehouseFromJson) Asset? warehouse,

    /// [qrCode] is the QR code of the package, it contains the URI `tenvio://orders/:orderId/packages/:packageId`.
    String? qrCode,

    /// [items] are the quantities of matrix items included in the package.
    List<TenvioPackageQuantity>? items,

    /// [totalItems] is the total number of physical items included in the package.
    int? totalItems,

    /// [destinationType] is the type of the destination.
    @JsonKey(fromJson: _tenvioDestinationTypeFromJson) TenvioDestinationType? destinationType,

    /// [destinationWarehouse] is the warehouse destination of the package.
    @JsonKey(fromJson: _tenvioWarehouseFromJson) Asset? destinationWarehouse,

    /// [destinationWarehouseId] is the identifier of the warehouse destination of the package.
    String? destinationWarehouseId,

    /// [destinationUser] is the user destination of the package.
    User? destinationUser,

    /// [destinationUserId] is the identifier of the user destination of the package.
    String? destinationUserId,

    /// [destinationUnregistered] is the unregistered user destination of the package.
    TenvioUnregisteredUser? destinationUnregistered,

    /// [status] is the status of the package.
    @JsonKey(unknownEnumValue: TenvioPackageStatus.unknown) required TenvioPackageStatus status,

    /// [dropOffFailedReason] is the reason why the drop off of the package failed.
    String? dropOffFailedReason,

    /// [packers] are the users in charge of packaging.
    List<User>? packers,

    /// [packersIds] are the identifiers of the users in charge of packaging.
    List<String>? packersIds,

    /// [driver] is the user in charge of delivering the package.
    User? driver,

    /// [driverId] is the identifier of the user in charge of delivering the package.
    String? driverId,

    /// [appId] is the identifier of the app that created the package.
    String? appId,

    /// [createdAt] is the date when the package was created.
    @TimestampConverter() required DateTime createdAt,

    /// [updatedAt] is the date when the package was last updated.
    @TimestampConverter() required DateTime updatedAt,

    /// [isCurrent] indicates that the driver set this package as the next to be delivered.
    @Default(false) bool isCurrent,

    /// [history] is the history of the package.
    List<TenvioPackageHistory>? history,

    /// [requiresPhotos] indicates if the package requires photos to be taken.
    @Default(false) bool requiresPhotos,

    /// [signature] is the signature of the receiver.
    String? signature,
  }) = _TenvioPackage;

  /// Deserializes a [TenvioPackage] from a JSON map.
  factory TenvioPackage.fromJson(Map<String, dynamic> json) => _$TenvioPackageFromJson(json);

  // coverage:ignore-start
  /// GraphQL fragment with the fields shared by every [TenvioPackage] selection.
  ///
  /// Selects the package, its items, destination and warehouse. The `history`, `signature`, `order`, `packers`,
  /// `driver`, `totalItems` and `appId` are not selected, the callers that need them add the fields.
  static GqlFragment get fragment => GqlFragment(
    name: 'tenvioPackageFragment',
    onType: 'TenvioPackage',
    fields: [
      GqlField(name: 'id'),
      GqlField(name: 'orderId'),
      GqlField(name: 'trackingId'),
      GqlField(name: 'status'),
      GqlField(name: 'qrCode'),
      GqlField(name: 'requiresPhotos'),
      GqlField(name: 'isCurrent'),
      GqlField(name: 'dropOffFailedReason'),
      GqlField(name: 'driverId'),
      GqlField(name: 'createdAt'),
      GqlField(name: 'updatedAt'),
      GqlField(name: 'warehouseId'),
      GqlField(name: 'warehouse')
        ..add(GqlField(name: 'id'))
        ..add(GqlField(name: 'name')),
      GqlField(name: 'items')
        ..add(GqlField(name: 'quantity'))
        ..add(GqlField(name: 'matrixId'))
        ..add(
          GqlField(name: 'matrix')
            ..add(GqlField(name: 'id'))
            ..add(GqlField(name: 'name'))
            ..add(GqlField(name: 'code')),
        ),
      GqlField(name: 'destinationType'),
      GqlField(name: 'destinationWarehouseId'),
      GqlField(name: 'destinationWarehouse')
        ..add(GqlField(name: 'id'))
        ..add(GqlField(name: 'name'))
        ..add(GqlField(name: 'mode'))
        ..add(GqlField(name: 'dynamicIcon', fragment: Avatar.fragment))
        ..add(
          GqlField(name: 'points')
            ..add(GqlField(name: 'latitude'))
            ..add(GqlField(name: 'longitude')),
        )
        ..add(
          GqlField(name: 'staticPosition')
            ..add(GqlField(name: 'latitude'))
            ..add(GqlField(name: 'longitude')),
        ),
      GqlField(name: 'destinationUserId'),
      GqlField(name: 'destinationUser')
        ..add(GqlField(name: 'id'))
        ..add(GqlField(name: 'name'))
        ..add(GqlField(name: 'dynamicAvatar', fragment: Avatar.fragment))
        ..add(GqlField(name: 'tenvioAddress'))
        ..add(GqlField(name: 'tenvioLatitude'))
        ..add(GqlField(name: 'tenvioLongitude'))
        ..add(GqlField(name: 'tenvioAddressIsPlusCode')),
      GqlField(name: 'destinationUnregistered', fragment: TenvioUnregisteredUser.fragment),
    ],
  );
  // coverage:ignore-end

  // coverage:ignore-start
  /// Fetches the packages of the app [appId], with the base [fragment] selection.
  ///
  /// Returns the list of packages, or an empty list on any error ([onResponse] receives the status).
  static Future<List<TenvioPackage>> fetchAll({
    /// The API token for authentication. Obtain via the `login` mutation on the GraphQL API.
    required String apiToken,

    /// The Layrz GraphQL API endpoint (e.g., `https://api.example.com/graphql`).
    required Uri uri,

    /// The identifier of the registered app.
    required String appId,

    /// Optional maximum number of packages to return.
    int? limit,

    /// Optional number of packages to skip.
    int? offset,

    /// Optional callback invoked with the [ApiStatus] of the response when the status is not ok.
    void Function(ApiStatus status)? onResponse,
  }) {
    return _tenvioQueryList<TenvioPackage>(
      logTag: 'TenvioPackage/fetchAll',
      operation: 'tenvioPackages',
      uri: uri,
      apiToken: apiToken,
      variables: [
        _tenvioAppIdVariable(appId),
        _tenvioIdVariable('id', null, isRequired: false),
        ..._tenvioPaginationVariables(limit: limit, offset: offset),
      ],
      result: GqlField(name: 'result', fragment: fragment),
      fromJson: TenvioPackage.fromJson,
      onResponse: onResponse,
    );
  }
  // coverage:ignore-end

  // coverage:ignore-start
  /// Fetches a single package of the app [appId] by [id], with the details: the base [fragment] plus the `signature`
  /// and the `history` ([TenvioPackageHistory.detailedFragment]).
  ///
  /// Returns the package, or `null` when it does not exist or on any error ([onResponse] receives the status).
  static Future<TenvioPackage?> fetch({
    /// The identifier of the package to fetch.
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
    return _tenvioQueryFirst<TenvioPackage>(
      logTag: 'TenvioPackage/fetch',
      operation: 'tenvioPackages',
      uri: uri,
      apiToken: apiToken,
      variables: [_tenvioAppIdVariable(appId), _tenvioIdVariable('id', id, isRequired: false)],
      result: GqlField(name: 'result', fragment: fragment)
        ..add(GqlField(name: 'signature'))
        ..add(GqlField(name: 'history', fragment: TenvioPackageHistory.detailedFragment)),
      fromJson: TenvioPackage.fromJson,
      onResponse: onResponse,
    );
  }
  // coverage:ignore-end

  // coverage:ignore-start
  /// Fetches the package that is currently open (being packed) in the order [orderId] (`openTenvioPackage`).
  ///
  /// Only selects `id`, `status`, `trackingId`, `qrCode`, `createdAt` and `updatedAt`.
  ///
  /// Returns the package, or `null` when there is none or on any error ([onResponse] receives the status).
  static Future<TenvioPackage?> open({
    /// The identifier of the order of the open package.
    required String orderId,

    /// The API token for authentication. Obtain via the `login` mutation on the GraphQL API.
    required String apiToken,

    /// The Layrz GraphQL API endpoint (e.g., `https://api.example.com/graphql`).
    required Uri uri,

    /// The identifier of the registered app.
    required String appId,

    /// Optional callback invoked with the [ApiStatus] of the response when the status is not ok.
    void Function(ApiStatus status)? onResponse,
  }) async {
    final (status, _, package) = await _tenvioPerform<TenvioPackage?>(
      isMutation: false,
      logTag: 'TenvioPackage/open',
      operation: 'openTenvioPackage',
      uri: uri,
      apiToken: apiToken,
      variables: [_tenvioAppIdVariable(appId), _tenvioIdVariable('orderId', orderId)],
      result: _lightResultField(),
      decoder: (json) => json == null ? null : TenvioPackage.fromJson(Map<String, dynamic>.from(json as Map)),
      onResponse: onResponse,
    );
    return status == ApiStatus.ok ? package : null;
  }
  // coverage:ignore-end

  // coverage:ignore-start
  /// Tracks a package by its [trackingId] (`trackTenvioPackage`).
  ///
  /// This is the only Tenvio operation where authentication and the app are optional: [apiToken] and [appId] may be
  /// `null` for a public tracking.
  ///
  /// Returns the tracking information, or `null` when the package does not exist or on any error ([onResponse]
  /// receives the status).
  static Future<TrackedTenvioPackage?> track({
    /// The tracking number of the package.
    required String trackingId,

    /// The Layrz GraphQL API endpoint (e.g., `https://api.example.com/graphql`).
    required Uri uri,

    /// The API token for authentication. Optional, the connector only sends the `Authorization` header when it is set.
    String? apiToken,

    /// The identifier of the registered app. Optional.
    String? appId,

    /// Optional callback invoked with the [ApiStatus] of the response when the status is not ok.
    void Function(ApiStatus status)? onResponse,
  }) async {
    final (status, _, tracked) = await _tenvioPerform<TrackedTenvioPackage?>(
      isMutation: false,
      logTag: 'TenvioPackage/track',
      operation: 'trackTenvioPackage',
      uri: uri,
      apiToken: apiToken,
      variables: [
        GqlVariable(name: 'trackingId', type: GqlVariableType.string, isRequired: true, value: trackingId),
        _tenvioIdVariable('appId', appId, isRequired: false),
      ],
      result: GqlField(name: 'result', fragment: TrackedTenvioPackage.fragment),
      decoder: (json) => json == null ? null : TrackedTenvioPackage.fromJson(Map<String, dynamic>.from(json as Map)),
      onResponse: onResponse,
    );
    return status == ApiStatus.ok ? tracked : null;
  }
  // coverage:ignore-end

  // coverage:ignore-start
  /// Fetches the packages that the authenticated user is receiving in the app [appId] (`receivingTenvioPackages`).
  ///
  /// Returns the list of tracked packages, or an empty list on any error ([onResponse] receives the status).
  static Future<List<TrackedTenvioPackage>> fetchReceiving({
    /// The API token for authentication. Obtain via the `login` mutation on the GraphQL API.
    required String apiToken,

    /// The Layrz GraphQL API endpoint (e.g., `https://api.example.com/graphql`).
    required Uri uri,

    /// The identifier of the registered app.
    required String appId,

    /// Optional tracking number to filter by.
    String? trackingId,

    /// Optional maximum number of packages to return.
    int? limit,

    /// Optional number of packages to skip.
    int? offset,

    /// Optional callback invoked with the [ApiStatus] of the response when the status is not ok.
    void Function(ApiStatus status)? onResponse,
  }) {
    return _tenvioQueryList<TrackedTenvioPackage>(
      logTag: 'TenvioPackage/fetchReceiving',
      operation: 'receivingTenvioPackages',
      uri: uri,
      apiToken: apiToken,
      variables: [
        _tenvioAppIdVariable(appId),
        GqlVariable(name: 'trackingId', type: GqlVariableType.string, value: trackingId),
        ..._tenvioPaginationVariables(limit: limit, offset: offset),
      ],
      result: GqlField(name: 'result', fragment: TrackedTenvioPackage.fragment),
      fromJson: TrackedTenvioPackage.fromJson,
      onResponse: onResponse,
    );
  }
  // coverage:ignore-end

  // coverage:ignore-start
  /// Creates a new package in the order [orderId] (`initializeTenvioPackage`), optionally with a custom [trackingId].
  ///
  /// Only selects `id`, `status`, `trackingId`, `qrCode`, `createdAt` and `updatedAt`.
  ///
  /// Returns a [StandardResponse] tuple of `(ApiStatus, errors, TenvioPackage?)`: on any non-ok status the result is
  /// `null` ([onResponse] receives the status).
  static Future<StandardResponse<TenvioPackage>> initialize({
    /// The identifier of the order where the package is created.
    required String orderId,

    /// The API token for authentication. Obtain via the `login` mutation on the GraphQL API.
    required String apiToken,

    /// The Layrz GraphQL API endpoint (e.g., `https://api.example.com/graphql`).
    required Uri uri,

    /// The identifier of the registered app.
    required String appId,

    /// Optional custom tracking number, it must be unique.
    String? trackingId,

    /// Optional callback invoked with the [ApiStatus] of the response when the status is not ok.
    void Function(ApiStatus status)? onResponse,
  }) {
    return _tenvioMutateEntity<TenvioPackage>(
      logTag: 'TenvioPackage/initialize',
      operation: 'initializeTenvioPackage',
      uri: uri,
      apiToken: apiToken,
      variables: [
        _tenvioAppIdVariable(appId),
        _tenvioIdVariable('orderId', orderId),
        GqlVariable(name: 'trackingId', type: GqlVariableType.string, value: trackingId),
      ],
      result: _lightResultField(),
      fromJson: TenvioPackage.fromJson,
      onResponse: onResponse,
    );
  }
  // coverage:ignore-end

  // coverage:ignore-start
  /// Loads [quantity] items of the matrix item [matrixId] into the package [packageId] of the order [orderId]
  /// (`loadTenvioItemsIntoAPackage`). The operation has no `result`.
  ///
  /// Returns a [StandardResponse] tuple of `(ApiStatus, errors, bool?)`: the result is `true` on success and `null`
  /// otherwise ([onResponse] receives the status).
  static Future<StandardResponse<bool>> loadItems({
    /// The identifier of the order.
    required String orderId,

    /// The identifier of the package to load the items into.
    required String packageId,

    /// The identifier of the matrix item to load.
    required String matrixId,

    /// The quantity of items to load.
    required int quantity,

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
    return _tenvioMutateVoid(
      logTag: 'TenvioPackage/loadItems',
      operation: 'loadTenvioItemsIntoAPackage',
      uri: uri,
      apiToken: apiToken,
      variables: [
        _tenvioAppIdVariable(appId),
        _tenvioIdVariable('orderId', orderId),
        _tenvioIdVariable('packageId', packageId),
        _tenvioIdVariable('matrixId', matrixId),
        GqlVariable(name: 'quantity', type: GqlVariableType.int, isRequired: true, value: quantity),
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
  /// Closes the current package [packageId] of the order [orderId] (`closeCurrentTenvioPackage`). The operation has no
  /// `result`.
  ///
  /// Returns a [StandardResponse] tuple of `(ApiStatus, errors, bool?)`: the result is `true` on success and `null`
  /// otherwise ([onResponse] receives the status).
  static Future<StandardResponse<bool>> closeCurrent({
    /// The identifier of the order.
    required String orderId,

    /// The identifier of the package to close.
    required String packageId,

    /// The API token for authentication. Obtain via the `login` mutation on the GraphQL API.
    required String apiToken,

    /// The Layrz GraphQL API endpoint (e.g., `https://api.example.com/graphql`).
    required Uri uri,

    /// The identifier of the registered app.
    required String appId,

    /// Optional callback invoked with the [ApiStatus] of the response when the status is not ok.
    void Function(ApiStatus status)? onResponse,
  }) {
    return _tenvioMutateVoid(
      logTag: 'TenvioPackage/closeCurrent',
      operation: 'closeCurrentTenvioPackage',
      uri: uri,
      apiToken: apiToken,
      variables: [
        _tenvioAppIdVariable(appId),
        _tenvioIdVariable('orderId', orderId),
        _tenvioIdVariable('packageId', packageId),
      ],
      onResponse: onResponse,
    );
  }
  // coverage:ignore-end

  // coverage:ignore-start
  /// Generates the label of the package [packageId] (`generateTenvioPackageLabel`).
  ///
  /// Returns the label as a base64 encoded PNG image, or `null` on any error ([onResponse] receives the status).
  static Future<String?> generateLabel({
    /// The identifier of the package to generate the label for.
    required String packageId,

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
      logTag: 'TenvioPackage/generateLabel',
      operation: 'generateTenvioPackageLabel',
      uri: uri,
      apiToken: apiToken,
      appId: appId,
      idName: 'packageId',
      idValue: packageId,
      format: format,
      onResponse: onResponse,
    );
  }
  // coverage:ignore-end

  // coverage:ignore-start
  /// The minimal `result` selection used by [open] and [initialize].
  static GqlField _lightResultField() => GqlField(name: 'result')
    ..add(GqlField(name: 'id'))
    ..add(GqlField(name: 'status'))
    ..add(GqlField(name: 'trackingId'))
    ..add(GqlField(name: 'qrCode'))
    ..add(GqlField(name: 'createdAt'))
    ..add(GqlField(name: 'updatedAt'));
  // coverage:ignore-end
}
