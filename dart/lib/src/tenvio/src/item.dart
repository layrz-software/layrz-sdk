part of '../tenvio.dart';

/// Immutable physical item of Tenvio: one unit of a [TenvioMatrixItem] located in a warehouse, at a customer, in a
/// package or dispatched.
///
/// Use [TenvioItemInput] to create or update an item.
@freezed
abstract class TenvioItem with _$TenvioItem {
  /// Private constructor used by the code generator.
  const TenvioItem._();

  /// Constructs an immutable [TenvioItem].
  const factory TenvioItem({
    /// [id] is the unique identifier of the item.
    required String id,

    /// [matrixId] is the identifier of the matrix item of this item.
    String? matrixId,

    /// [matrix] is the matrix item of this item.
    TenvioMatrixItem? matrix,

    /// [location] is the location of the item.
    @JsonKey(unknownEnumValue: TenvioItemLocation.unknown) TenvioItemLocation? location,

    /// [status] is the status of the item.
    @JsonKey(fromJson: _tenvioItemStatusFromJson) TenvioItemStatus? status,

    /// [address] is the address of the item. Only available when the item is at the customer.
    String? address,

    /// [pickupDate] is the date when the item was picked up by the carrier. Only available when the item is at the
    /// customer.
    @TimestampOrNullConverter() DateTime? pickupDate,

    /// [customProperties] are the values of the custom properties of the item, the key is the name of the property.
    @DynamicMapConverterNullable() Map<String, dynamic>? customProperties,

    /// [warehouse] is the warehouse where the item is located. Only available when the item is in the warehouse.
    @JsonKey(fromJson: _tenvioWarehouseFromJson) Asset? warehouse,

    /// [warehouseId] is the identifier of the warehouse where the item is located.
    String? warehouseId,

    /// [packageId] is the identifier of the package where the item is included.
    String? packageId,

    /// [package] is the package where the item is included.
    TenvioPackage? package,

    /// [orderId] is the identifier of the order where the item is included.
    String? orderId,

    /// [order] is the order where the item is included.
    TenvioOrder? order,

    /// [createdAt] is the date when the item was created.
    @TimestampOrNullConverter() DateTime? createdAt,

    /// [updatedAt] is the date when the item was updated.
    @TimestampOrNullConverter() DateTime? updatedAt,
  }) = _TenvioItem;

  /// Deserializes a [TenvioItem] from a JSON map.
  factory TenvioItem.fromJson(Map<String, dynamic> json) => _$TenvioItemFromJson(json);

  // coverage:ignore-start
  /// GraphQL fragment with the fields shared by every [TenvioItem] selection.
  ///
  /// Selects the item, its warehouse (id, name and mode) and its matrix item (id, name, code and the custom properties
  /// definition). The linked package and order are not selected, the callers that need them add the fields.
  static GqlFragment get fragment => GqlFragment(
    name: 'tenvioItemFragment',
    onType: 'TenvioItem',
    fields: [
      GqlField(name: 'id'),
      GqlField(name: 'location'),
      GqlField(name: 'status'),
      GqlField(name: 'address'),
      GqlField(name: 'pickupDate'),
      GqlField(name: 'customProperties'),
      GqlField(name: 'packageId'),
      GqlField(name: 'orderId'),
      GqlField(name: 'createdAt'),
      GqlField(name: 'updatedAt'),
      GqlField(name: 'warehouseId'),
      GqlField(name: 'warehouse')
        ..add(GqlField(name: 'id'))
        ..add(GqlField(name: 'name'))
        ..add(GqlField(name: 'mode')),
      GqlField(name: 'matrixId'),
      GqlField(name: 'matrix')
        ..add(GqlField(name: 'id'))
        ..add(GqlField(name: 'name'))
        ..add(GqlField(name: 'code'))
        ..add(GqlField(name: 'customProperties', fragment: TenvioCustomProperty.fragment)),
    ],
  );
  // coverage:ignore-end

  // coverage:ignore-start
  /// Fetches the items of the app [appId].
  ///
  /// Returns the list of items, or an empty list on any error ([onResponse] receives the status).
  static Future<List<TenvioItem>> fetchAll({
    /// The API token for authentication. Obtain via the `login` mutation on the GraphQL API.
    required String apiToken,

    /// The Layrz GraphQL API endpoint (e.g., `https://api.example.com/graphql`).
    required Uri uri,

    /// The identifier of the registered app.
    required String appId,

    /// Optional maximum number of items to return.
    int? limit,

    /// Optional number of items to skip.
    int? offset,

    /// Optional callback invoked with the [ApiStatus] of the response when the status is not ok.
    void Function(ApiStatus status)? onResponse,
  }) {
    return _tenvioQueryList<TenvioItem>(
      logTag: 'TenvioItem/fetchAll',
      operation: 'tenvioItems',
      uri: uri,
      apiToken: apiToken,
      variables: [
        _tenvioAppIdVariable(appId),
        _tenvioIdVariable('id', null, isRequired: false),
        ..._tenvioPaginationVariables(limit: limit, offset: offset),
      ],
      result: GqlField(name: 'result', fragment: fragment),
      fromJson: TenvioItem.fromJson,
      onResponse: onResponse,
    );
  }
  // coverage:ignore-end

  // coverage:ignore-start
  /// Fetches a single item of the app [appId] by [id].
  ///
  /// Returns the item, or `null` when it does not exist or on any error ([onResponse] receives the status).
  static Future<TenvioItem?> fetch({
    /// The identifier of the item to fetch.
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
    return _tenvioQueryFirst<TenvioItem>(
      logTag: 'TenvioItem/fetch',
      operation: 'tenvioItems',
      uri: uri,
      apiToken: apiToken,
      variables: [_tenvioAppIdVariable(appId), _tenvioIdVariable('id', id, isRequired: false)],
      result: GqlField(name: 'result', fragment: fragment),
      fromJson: TenvioItem.fromJson,
      onResponse: onResponse,
    );
  }
  // coverage:ignore-end

  // coverage:ignore-start
  /// Deletes the items identified by [ids] (`deleteTenvioItems`). The operation has no `result`.
  ///
  /// Returns `true` when the server reports success, `false` otherwise ([onResponse] receives the status).
  static Future<bool> deleteMultiple({
    /// The identifiers of the items to delete.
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
      logTag: 'TenvioItem/deleteMultiple',
      operation: 'deleteTenvioItems',
      uri: uri,
      apiToken: apiToken,
      appId: appId,
      ids: ids,
      onResponse: onResponse,
    );
  }
  // coverage:ignore-end

  // coverage:ignore-start
  /// Generates the label of the item [itemId] (`generateTenvioItemLabel`).
  ///
  /// Returns the label as a base64 encoded PNG image, or `null` on any error ([onResponse] receives the status).
  static Future<String?> generateLabel({
    /// The identifier of the item to generate the label for.
    required String itemId,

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
      logTag: 'TenvioItem/generateLabel',
      operation: 'generateTenvioItemLabel',
      uri: uri,
      apiToken: apiToken,
      appId: appId,
      idName: 'itemId',
      idValue: itemId,
      format: format,
      onResponse: onResponse,
    );
  }
  // coverage:ignore-end

  // coverage:ignore-start
  /// Registers [quantity] identical items of the matrix item [matrixId] in the warehouse [warehouseId]
  /// (`bulkAddTenvioItem`).
  ///
  /// [customProperties] are the values of the custom properties shared by every new item.
  ///
  /// Returns a [StandardResponse] tuple of `(ApiStatus, errors, List<TenvioItem>?)` with the created items, selecting
  /// only their `id`, `matrixId`, `warehouseId` and `customProperties`: on any non-ok status the result is `null`
  /// ([onResponse] receives the status).
  static Future<StandardResponse<List<TenvioItem>>> bulkAdd({
    /// The identifier of the matrix item of the new items.
    required String matrixId,

    /// The identifier of the warehouse where the new items are located.
    required String warehouseId,

    /// The quantity of items to register.
    required int quantity,

    /// The API token for authentication. Obtain via the `login` mutation on the GraphQL API.
    required String apiToken,

    /// The Layrz GraphQL API endpoint (e.g., `https://api.example.com/graphql`).
    required Uri uri,

    /// The identifier of the registered app.
    required String appId,

    /// The values of the custom properties shared by every new item.
    Map<String, dynamic> customProperties = const {},

    /// Optional callback invoked with the [ApiStatus] of the response when the status is not ok.
    void Function(ApiStatus status)? onResponse,
  }) {
    return _tenvioPerform<List<TenvioItem>>(
      isMutation: true,
      logTag: 'TenvioItem/bulkAdd',
      operation: 'bulkAddTenvioItem',
      uri: uri,
      apiToken: apiToken,
      variables: [
        _tenvioIdVariable('matrixId', matrixId),
        _tenvioAppIdVariable(appId),
        _tenvioIdVariable('warehouseId', warehouseId),
        GqlVariable(name: 'quantity', type: GqlVariableType.int, isRequired: true, value: quantity),
        GqlVariable(name: 'customProperties', type: GqlVariableType.json, value: customProperties),
      ],
      result: GqlField(name: 'result')
        ..add(GqlField(name: 'id'))
        ..add(GqlField(name: 'matrixId'))
        ..add(GqlField(name: 'warehouseId'))
        ..add(GqlField(name: 'customProperties')),
      decoder: (json) => _tenvioDecodeList(json, TenvioItem.fromJson),
      onResponse: onResponse,
    );
  }
  // coverage:ignore-end
}
