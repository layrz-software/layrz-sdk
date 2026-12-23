part of '../tenvio.dart';

/// Immutable quantity of a [TenvioMatrixItem] requested by a [TenvioOrder] (backend type `TenvioOrderItemQuantity`).
@freezed
abstract class TenvioItemQuantity with _$TenvioItemQuantity {
  /// Private constructor used by the code generator.
  const TenvioItemQuantity._();

  /// Constructs an immutable [TenvioItemQuantity].
  const factory TenvioItemQuantity({
    /// [quantity] is the requested quantity of the matrix item.
    int? quantity,

    /// [loadedQuantity] is the quantity of the matrix item already loaded in the order.
    int? loadedQuantity,

    /// [matrixId] is the identifier of the matrix item.
    String? matrixId,

    /// [matrix] is the matrix item.
    TenvioMatrixItem? matrix,

    /// [orderId] is the identifier of the order.
    String? orderId,

    /// [order] is the order.
    TenvioOrder? order,
  }) = _TenvioItemQuantity;

  /// Deserializes a [TenvioItemQuantity] from a JSON map.
  factory TenvioItemQuantity.fromJson(Map<String, dynamic> json) => _$TenvioItemQuantityFromJson(json);
}

/// Mutable input data for the quantity of a matrix item in a [TenvioOrderInput].
///
/// It is serialized as the `TenvioItemQuantityInput` GraphQL input type.
@unfreezed
abstract class TenvioItemQuantityInput with _$TenvioItemQuantityInput {
  /// Private constructor used by the code generator.
  TenvioItemQuantityInput._();

  /// Constructs a mutable [TenvioItemQuantityInput].
  factory TenvioItemQuantityInput({
    /// [quantity] is the requested quantity of the matrix item. Defaults to `0`.
    @Default(0) int quantity,

    /// [matrixId] is the identifier of the matrix item.
    String? matrixId,
  }) = _TenvioItemQuantityInput;

  /// Deserializes a [TenvioItemQuantityInput] from a JSON map.
  factory TenvioItemQuantityInput.fromJson(Map<String, dynamic> json) => _$TenvioItemQuantityInputFromJson(json);
}
