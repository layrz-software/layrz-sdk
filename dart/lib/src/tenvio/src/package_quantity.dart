part of '../tenvio.dart';

/// Immutable quantity of a [TenvioMatrixItem] inside a [TenvioPackage] (backend type `PackageItemQuantity`).
@freezed
abstract class TenvioPackageQuantity with _$TenvioPackageQuantity {
  /// Private constructor used by the code generator.
  const TenvioPackageQuantity._();

  /// Constructs an immutable [TenvioPackageQuantity].
  const factory TenvioPackageQuantity({
    /// [matrixId] is the identifier of the matrix item.
    required String matrixId,

    /// [matrix] is the matrix item.
    TenvioMatrixItem? matrix,

    /// [quantity] is the quantity of the matrix item inside the package.
    required int quantity,
  }) = _TenvioPackageQuantity;

  /// Deserializes a [TenvioPackageQuantity] from a JSON map.
  factory TenvioPackageQuantity.fromJson(Map<String, dynamic> json) => _$TenvioPackageQuantityFromJson(json);
}
