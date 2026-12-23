part of '../tenvio.dart';

/// Immutable group of photos taken for an order in a given stage (backend type `TenvioOrderPhotos`).
@freezed
abstract class TenvioOrderPhotos with _$TenvioOrderPhotos {
  /// Private constructor used by the code generator.
  const TenvioOrderPhotos._();

  /// Constructs an immutable [TenvioOrderPhotos].
  const factory TenvioOrderPhotos({
    /// [status] is the stage of the order when the photos were taken. The backend sends it as a plain string, see
    /// [TenvioOrderPhotoStatus] for the known values.
    String? status,

    /// [urls] are the URLs of the photos.
    @Default([]) List<String> urls,

    /// [packageId] is the identifier of the package related to the photos.
    String? packageId,

    /// [package] is the package related to the photos.
    TenvioPackage? package,
  }) = _TenvioOrderPhotos;

  /// Deserializes a [TenvioOrderPhotos] from a JSON map.
  factory TenvioOrderPhotos.fromJson(Map<String, dynamic> json) => _$TenvioOrderPhotosFromJson(json);

  /// The [status] as a [TenvioOrderPhotoStatus], or `null` when it is missing or not recognized.
  TenvioOrderPhotoStatus? get photoStatus => status == null ? null : TenvioOrderPhotoStatus.fromJson(status!);
}
