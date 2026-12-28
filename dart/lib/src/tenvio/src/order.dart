part of '../tenvio.dart';

/// Immutable warehouse order of Tenvio: the request to pick and pack a list of items for a destination.
///
/// Use [TenvioOrderInput] to create or update an order.
@freezed
abstract class TenvioOrder with _$TenvioOrder {
  /// Private constructor used by the code generator.
  const TenvioOrder._();

  /// Constructs an immutable [TenvioOrder].
  const factory TenvioOrder({
    /// [id] is the unique identifier of the order.
    required String id,

    /// [ownerId] is the identifier of the owner of the order.
    required String ownerId,

    /// [warehouse] is the warehouse where the order is located.
    @JsonKey(fromJson: _tenvioWarehouseFromJson) Asset? warehouse,

    /// [warehouseId] is the identifier of the warehouse where the order is located.
    String? warehouseId,

    /// [qrCode] is the QR code of the order, it contains the URI `tenvio://orders/:id`.
    String? qrCode,

    /// [status] is the status of the order.
    @JsonKey(unknownEnumValue: TenvioOrderStatus.unknown) required TenvioOrderStatus status,

    /// [destinationType] is the type of the destination.
    @JsonKey(fromJson: _tenvioDestinationTypeFromJson) TenvioDestinationType? destinationType,

    /// [destinationWarehouse] is the warehouse destination of the order.
    @JsonKey(fromJson: _tenvioWarehouseFromJson) Asset? destinationWarehouse,

    /// [destinationWarehouseId] is the identifier of the warehouse destination of the order.
    String? destinationWarehouseId,

    /// [destinationUser] is the user destination of the order.
    User? destinationUser,

    /// [destinationUserId] is the identifier of the user destination of the order.
    String? destinationUserId,

    /// [destinationUnregistered] is the unregistered user destination of the order.
    TenvioUnregisteredUser? destinationUnregistered,

    /// [notes] are the notes of the order.
    @Default([]) List<String> notes,

    /// [requiresPhotos] indicates if the order requires photos every time it changes its status.
    bool? requiresPhotos,

    /// [highPriority] indicates if the order is high priority.
    bool? highPriority,

    /// [packers] are the users assigned to pack the order.
    List<User>? packers,

    /// [packersIds] are the identifiers of the users assigned to pack the order.
    List<String>? packersIds,

    /// [itemQuantities] are the quantities of matrix items requested by the order.
    List<TenvioItemQuantity>? itemQuantities,

    /// [items] are the physical items included in the order.
    List<TenvioItem>? items,

    /// [itemsIds] are the identifiers of the physical items included in the order.
    List<String>? itemsIds,

    /// [statusPhotos] are the photos of the order grouped by the stage when they were taken.
    List<TenvioOrderPhotos>? statusPhotos,

    /// [createdAt] is the date when the order was created.
    @TimestampOrNullConverter() DateTime? createdAt,

    /// [updatedAt] is the date when the order was last updated.
    @TimestampOrNullConverter() DateTime? updatedAt,
  }) = _TenvioOrder;

  /// Deserializes a [TenvioOrder] from a JSON map.
  factory TenvioOrder.fromJson(Map<String, dynamic> json) => _$TenvioOrderFromJson(json);

  /// The human readable label of the order: its [id] in base 36, padded to six characters.
  String get orderId => LayrzNumber.toSystem(int.parse(id)).padLeft(6, '0');

  // coverage:ignore-start
  /// GraphQL fragment with the fields shared by every [TenvioOrder] selection.
  ///
  /// Selects the order with its warehouse, packers, destination, and the matrix item (id, name and code) of each item
  /// quantity. The physical `items`, `itemsIds` and `statusPhotos` are not selected, the callers that need them add
  /// the fields.
  static GqlFragment get fragment => GqlFragment(
    name: 'tenvioOrderFragment',
    onType: 'TenvioOrder',
    fields: [
      GqlField(name: 'id'),
      GqlField(name: 'ownerId'),
      GqlField(name: 'qrCode'),
      GqlField(name: 'status'),
      GqlField(name: 'notes'),
      GqlField(name: 'requiresPhotos'),
      GqlField(name: 'highPriority'),
      GqlField(name: 'createdAt'),
      GqlField(name: 'updatedAt'),
      GqlField(name: 'warehouseId'),
      GqlField(name: 'warehouse')
        ..add(GqlField(name: 'id'))
        ..add(GqlField(name: 'name')),
      GqlField(name: 'packersIds'),
      GqlField(name: 'packers')
        ..add(GqlField(name: 'id'))
        ..add(GqlField(name: 'name')),
      GqlField(name: 'destinationType'),
      GqlField(name: 'destinationWarehouseId'),
      GqlField(name: 'destinationWarehouse')
        ..add(GqlField(name: 'id'))
        ..add(GqlField(name: 'name'))
        ..add(GqlField(name: 'dynamicIcon', fragment: Avatar.fragment)),
      GqlField(name: 'destinationUserId'),
      GqlField(name: 'destinationUser')
        ..add(GqlField(name: 'id'))
        ..add(GqlField(name: 'name'))
        ..add(GqlField(name: 'dynamicAvatar', fragment: Avatar.fragment)),
      GqlField(name: 'destinationUnregistered', fragment: TenvioUnregisteredUser.fragment),
      GqlField(name: 'itemQuantities')
        ..add(GqlField(name: 'quantity'))
        ..add(GqlField(name: 'loadedQuantity'))
        ..add(GqlField(name: 'matrixId'))
        ..add(
          GqlField(name: 'matrix')
            ..add(GqlField(name: 'id'))
            ..add(GqlField(name: 'name'))
            ..add(GqlField(name: 'code')),
        ),
    ],
  );
  // coverage:ignore-end

  // coverage:ignore-start
  /// Fetches the orders of the app [appId].
  ///
  /// Returns the list of orders, or an empty list on any error ([onResponse] receives the status).
  static Future<List<TenvioOrder>> fetchAll({
    /// The API token for authentication. Obtain via the `login` mutation on the GraphQL API.
    required String apiToken,

    /// The Layrz GraphQL API endpoint (e.g., `https://api.example.com/graphql`).
    required Uri uri,

    /// The identifier of the registered app.
    required String appId,

    /// Optional maximum number of orders to return.
    int? limit,

    /// Optional number of orders to skip.
    int? offset,

    /// Optional callback invoked with the [ApiStatus] of the response when the status is not ok.
    void Function(ApiStatus status)? onResponse,
  }) {
    return _tenvioQueryList<TenvioOrder>(
      logTag: 'TenvioOrder/fetchAll',
      operation: 'tenvioOrders',
      uri: uri,
      apiToken: apiToken,
      variables: [
        _tenvioAppIdVariable(appId),
        _tenvioIdVariable('id', null, isRequired: false),
        ..._tenvioPaginationVariables(limit: limit, offset: offset),
      ],
      result: GqlField(name: 'result', fragment: fragment),
      fromJson: TenvioOrder.fromJson,
      onResponse: onResponse,
    );
  }
  // coverage:ignore-end

  // coverage:ignore-start
  /// Fetches a single order of the app [appId] by [id].
  ///
  /// Returns the order, or `null` when it does not exist or on any error ([onResponse] receives the status).
  static Future<TenvioOrder?> fetch({
    /// The identifier of the order to fetch.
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
    return _tenvioQueryFirst<TenvioOrder>(
      logTag: 'TenvioOrder/fetch',
      operation: 'tenvioOrders',
      uri: uri,
      apiToken: apiToken,
      variables: [_tenvioAppIdVariable(appId), _tenvioIdVariable('id', id, isRequired: false)],
      result: GqlField(name: 'result', fragment: fragment),
      fromJson: TenvioOrder.fromJson,
      onResponse: onResponse,
    );
  }
  // coverage:ignore-end

  // coverage:ignore-start
  /// Creates an empty draft order in the warehouse [warehouseId] (`initializeTenvioOrder`).
  ///
  /// Returns a [StandardResponse] tuple of `(ApiStatus, errors, TenvioOrder?)`: on any non-ok status the result is
  /// `null` ([onResponse] receives the status).
  static Future<StandardResponse<TenvioOrder>> initialize({
    /// The identifier of the warehouse where the order is created.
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
    return _tenvioMutateEntity<TenvioOrder>(
      logTag: 'TenvioOrder/initialize',
      operation: 'initializeTenvioOrder',
      uri: uri,
      apiToken: apiToken,
      variables: [_tenvioAppIdVariable(appId), _tenvioIdVariable('warehouseId', warehouseId)],
      result: GqlField(name: 'result', fragment: fragment),
      fromJson: TenvioOrder.fromJson,
      onResponse: onResponse,
    );
  }
  // coverage:ignore-end

  // coverage:ignore-start
  /// Starts the packing of the order [orderId] (`startPackingTenvioOrder`).
  ///
  /// Returns a [StandardResponse] tuple of `(ApiStatus, errors, TenvioOrder?)`: on any non-ok status the result is
  /// `null` ([onResponse] receives the status).
  static Future<StandardResponse<TenvioOrder>> startPacking({
    /// The identifier of the order to start packing.
    required String orderId,

    /// The API token for authentication. Obtain via the `login` mutation on the GraphQL API.
    required String apiToken,

    /// The Layrz GraphQL API endpoint (e.g., `https://api.example.com/graphql`).
    required Uri uri,

    /// The identifier of the registered app.
    required String appId,

    /// Optional callback invoked with the [ApiStatus] of the response when the status is not ok.
    void Function(ApiStatus status)? onResponse,
  }) {
    return _tenvioMutateEntity<TenvioOrder>(
      logTag: 'TenvioOrder/startPacking',
      operation: 'startPackingTenvioOrder',
      uri: uri,
      apiToken: apiToken,
      variables: [_tenvioAppIdVariable(appId), _tenvioIdVariable('orderId', orderId)],
      result: GqlField(name: 'result', fragment: fragment),
      fromJson: TenvioOrder.fromJson,
      onResponse: onResponse,
    );
  }
  // coverage:ignore-end

  // coverage:ignore-start
  /// Closes the order [orderId] (`closeTenvioOrder`).
  ///
  /// Returns a [StandardResponse] tuple of `(ApiStatus, errors, TenvioOrder?)`: on any non-ok status the result is
  /// `null` ([onResponse] receives the status).
  static Future<StandardResponse<TenvioOrder>> close({
    /// The identifier of the order to close.
    required String orderId,

    /// The API token for authentication. Obtain via the `login` mutation on the GraphQL API.
    required String apiToken,

    /// The Layrz GraphQL API endpoint (e.g., `https://api.example.com/graphql`).
    required Uri uri,

    /// The identifier of the registered app.
    required String appId,

    /// Optional callback invoked with the [ApiStatus] of the response when the status is not ok.
    void Function(ApiStatus status)? onResponse,
  }) {
    return _tenvioMutateEntity<TenvioOrder>(
      logTag: 'TenvioOrder/close',
      operation: 'closeTenvioOrder',
      uri: uri,
      apiToken: apiToken,
      variables: [_tenvioAppIdVariable(appId), _tenvioIdVariable('orderId', orderId)],
      result: GqlField(name: 'result', fragment: fragment),
      fromJson: TenvioOrder.fromJson,
      onResponse: onResponse,
    );
  }
  // coverage:ignore-end
}
