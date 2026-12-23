part of '../tenvio.dart';

/// Mutable input data for creating or updating a [TenvioOrder].
///
/// It is serialized as the `TenvioOrderInput` GraphQL input type. The backend only edits existing orders, so [id] is
/// required by [save]: create the draft with [TenvioOrder.initialize] first. The [TenvioOrderStatus.unknown] fallback
/// is never sent.
@unfreezed
abstract class TenvioOrderInput with _$TenvioOrderInput {
  /// Private constructor used by the code generator.
  TenvioOrderInput._();

  /// Constructs a mutable [TenvioOrderInput].
  factory TenvioOrderInput({
    /// [id] is the unique identifier of the order. The backend requires it to save (see [TenvioOrder.initialize]).
    String? id,

    /// [warehouseId] is the identifier of the warehouse where the order is located. The backend requires it.
    String? warehouseId,

    /// [status] is the status of the order. Defaults to [TenvioOrderStatus.draft].
    @JsonKey(unknownEnumValue: TenvioOrderStatus.unknown, includeIfNull: false, toJson: _tenvioOrderStatusToWire)
    @Default(TenvioOrderStatus.draft)
    TenvioOrderStatus status,

    /// [destinationType] is the type of the destination.
    @JsonKey(fromJson: _tenvioDestinationTypeFromJson) TenvioDestinationType? destinationType,

    /// [destinationWarehouseId] is the identifier of the warehouse destination of the order.
    String? destinationWarehouseId,

    /// [destinationUserId] is the identifier of the user destination of the order.
    String? destinationUserId,

    /// [destinationUnregistered] is the unregistered user destination of the order.
    TenvioUnregisteredUserInput? destinationUnregistered,

    /// [notes] are the notes of the order. Defaults to an empty list.
    @Default([]) List<String> notes,

    /// [requiresPhotos] indicates if the order requires photos every time it changes its status. Defaults to `false`.
    @Default(false) bool requiresPhotos,

    /// [highPriority] indicates if the order is high priority. Defaults to `false`.
    @Default(false) bool highPriority,

    /// [packersIds] are the identifiers of the users that pack the order. Defaults to an empty list.
    @Default([]) List<String> packersIds,

    /// [itemQuantities] are the quantities of matrix items requested by the order. Defaults to an empty list.
    @Default([]) List<TenvioItemQuantityInput> itemQuantities,
  }) = _TenvioOrderInput;

  /// Deserializes a [TenvioOrderInput] from a JSON map.
  factory TenvioOrderInput.fromJson(Map<String, dynamic> json) => _$TenvioOrderInputFromJson(json);

  /// The human readable label of the order, `N/A` when the order is new.
  String get orderId => id == null ? 'N/A' : LayrzNumber.toSystem(int.parse(id!)).padLeft(6, '0');

  // coverage:ignore-start
  /// Saves this order in the app [appId] (`editTenvioOrder`). The backend rejects an input without [id].
  ///
  /// When [shouldStart] is true the backend moves the order to [TenvioOrderStatus.pending].
  ///
  /// Returns a [StandardResponse] tuple of `(ApiStatus, errors, TenvioOrder?)`: on any non-ok status the result is
  /// `null` ([onResponse] receives the status).
  Future<StandardResponse<TenvioOrder>> save({
    /// The API token for authentication. Obtain via the `login` mutation on the GraphQL API.
    required String apiToken,

    /// The Layrz GraphQL API endpoint (e.g., `https://api.example.com/graphql`).
    required Uri uri,

    /// The identifier of the registered app.
    required String appId,

    /// Whether the order must start (change to [TenvioOrderStatus.pending]) after being saved.
    bool shouldStart = false,

    /// Optional callback invoked with the [ApiStatus] of the response when the status is not ok.
    void Function(ApiStatus status)? onResponse,
  }) {
    return _tenvioMutateEntity<TenvioOrder>(
      logTag: 'TenvioOrderInput/save',
      operation: 'editTenvioOrder',
      uri: uri,
      apiToken: apiToken,
      variables: [
        _tenvioAppIdVariable(appId),
        _tenvioDataVariable(inputType: 'TenvioOrderInput', value: toJson()),
        GqlVariable(name: 'shouldStart', type: GqlVariableType.boolean, value: shouldStart),
      ],
      result: GqlField(name: 'result', fragment: TenvioOrder.fragment),
      fromJson: TenvioOrder.fromJson,
      onResponse: onResponse,
    );
  }
  // coverage:ignore-end
}
