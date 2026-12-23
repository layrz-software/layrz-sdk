part of '../tenvio.dart';

/// Mutable input data for creating or updating a [TenvioItem].
///
/// It is serialized as the `TenvioItemInput` GraphQL input type. When [id] is `null`, [save] creates a new item;
/// otherwise it updates the existing one. The [TenvioItemLocation.unknown] fallback is never sent.
@unfreezed
abstract class TenvioItemInput with _$TenvioItemInput {
  /// Private constructor used by the code generator.
  TenvioItemInput._();

  /// Constructs a mutable [TenvioItemInput].
  factory TenvioItemInput({
    /// [id] is the unique identifier of the item, or `null` when creating a new one.
    String? id,

    /// [matrixId] is the identifier of the matrix item of the item. The backend requires it.
    String? matrixId,

    /// [location] is the location of the item. Defaults to [TenvioItemLocation.inWarehouse].
    @JsonKey(unknownEnumValue: TenvioItemLocation.unknown, includeIfNull: false, toJson: _tenvioItemLocationToWire)
    @Default(TenvioItemLocation.inWarehouse)
    TenvioItemLocation location,

    /// [address] is the address of the item. Only used when the item is at the customer.
    String? address,

    /// [pickupDate] is the date when the item was picked up by the carrier.
    @TimestampOrNullConverter() DateTime? pickupDate,

    /// [customProperties] are the values of the custom properties of the item. Defaults to an empty map.
    @Default({}) @DynamicMapConverter() Map<String, dynamic> customProperties,

    /// [warehouseId] is the identifier of the warehouse where the item is stored.
    String? warehouseId,
  }) = _TenvioItemInput;

  /// Deserializes a [TenvioItemInput] from a JSON map.
  factory TenvioItemInput.fromJson(Map<String, dynamic> json) => _$TenvioItemInputFromJson(json);

  // coverage:ignore-start
  /// Creates (`addTenvioItem`) or updates (`editTenvioItem`) this item in the app [appId].
  ///
  /// Returns a [StandardResponse] tuple of `(ApiStatus, errors, TenvioItem?)`: on any non-ok status the result is
  /// `null` ([onResponse] receives the status).
  Future<StandardResponse<TenvioItem>> save({
    /// The API token for authentication. Obtain via the `login` mutation on the GraphQL API.
    required String apiToken,

    /// The Layrz GraphQL API endpoint (e.g., `https://api.example.com/graphql`).
    required Uri uri,

    /// The identifier of the registered app.
    required String appId,

    /// Optional callback invoked with the [ApiStatus] of the response when the status is not ok.
    void Function(ApiStatus status)? onResponse,
  }) {
    return _tenvioMutateEntity<TenvioItem>(
      logTag: 'TenvioItemInput/save',
      operation: id == null ? 'addTenvioItem' : 'editTenvioItem',
      uri: uri,
      apiToken: apiToken,
      variables: [
        _tenvioAppIdVariable(appId),
        _tenvioDataVariable(inputType: 'TenvioItemInput', value: toJson()),
      ],
      result: GqlField(name: 'result', fragment: TenvioItem.fragment),
      fromJson: TenvioItem.fromJson,
      onResponse: onResponse,
    );
  }
  // coverage:ignore-end
}

/// Mutable input data of the bulk registration of items, see [TenvioItem.bulkAdd].
///
/// It is not a backend input type, the fields are sent as flat arguments of the `bulkAddTenvioItem` mutation.
@unfreezed
abstract class TenvioBulkInput with _$TenvioBulkInput {
  /// Private constructor used by the code generator.
  TenvioBulkInput._();

  /// Constructs a mutable [TenvioBulkInput].
  factory TenvioBulkInput({
    /// [customProperties] are the values of the custom properties shared by every new item. Defaults to an empty map.
    @Default({}) @DynamicMapConverter() Map<String, dynamic> customProperties,

    /// [matrixId] is the identifier of the matrix item of the new items.
    String? matrixId,

    /// [quantity] is the quantity of items to register.
    int? quantity,

    /// [warehouseId] is the identifier of the warehouse where the new items are located.
    String? warehouseId,
  }) = _TenvioBulkInput;

  /// Deserializes a [TenvioBulkInput] from a JSON map.
  factory TenvioBulkInput.fromJson(Map<String, dynamic> json) => _$TenvioBulkInputFromJson(json);

  // coverage:ignore-start
  /// Registers the items described by this input, see [TenvioItem.bulkAdd].
  ///
  /// When [matrixId], [warehouseId] or [quantity] is missing nothing is sent and the response is
  /// `(ApiStatus.badRequest, null, null)`.
  Future<StandardResponse<List<TenvioItem>>> save({
    /// The API token for authentication. Obtain via the `login` mutation on the GraphQL API.
    required String apiToken,

    /// The Layrz GraphQL API endpoint (e.g., `https://api.example.com/graphql`).
    required Uri uri,

    /// The identifier of the registered app.
    required String appId,

    /// Optional callback invoked with the [ApiStatus] of the response when the status is not ok.
    void Function(ApiStatus status)? onResponse,
  }) async {
    final matrixId = this.matrixId;
    final warehouseId = this.warehouseId;
    final quantity = this.quantity;
    if (matrixId == null || warehouseId == null || quantity == null) {
      onResponse?.call(ApiStatus.badRequest);
      return (ApiStatus.badRequest, null, null);
    }

    return TenvioItem.bulkAdd(
      matrixId: matrixId,
      warehouseId: warehouseId,
      quantity: quantity,
      customProperties: customProperties,
      apiToken: apiToken,
      uri: uri,
      appId: appId,
      onResponse: onResponse,
    );
  }
  // coverage:ignore-end
}
