part of '../tenvio.dart';

/// Mutable input data for the Tenvio destination (delivery address) of the authenticated user.
///
/// It is serialized as the `TenvioDestinationSetupInput` GraphQL input type, and [save] applies it.
@unfreezed
abstract class TenvioDestinationSetup with _$TenvioDestinationSetup {
  /// Private constructor used by the code generator.
  TenvioDestinationSetup._();

  /// Constructs a mutable [TenvioDestinationSetup].
  factory TenvioDestinationSetup({
    /// [address] is the address of the destination. Defaults to an empty string.
    @Default('') String address,

    /// [latitude] is the latitude of the destination.
    double? latitude,

    /// [longitude] is the longitude of the destination.
    double? longitude,

    /// [addressIsPlusCode] indicates if the [address] is a plus code. Defaults to `false`.
    @Default(false) bool addressIsPlusCode,
  }) = _TenvioDestinationSetup;

  /// Deserializes a [TenvioDestinationSetup] from a JSON map.
  factory TenvioDestinationSetup.fromJson(Map<String, dynamic> json) => _$TenvioDestinationSetupFromJson(json);

  // coverage:ignore-start
  /// Saves this destination for the authenticated user in the app [appId] (`tenvioDestinationSetup`).
  ///
  /// Returns a [StandardResponse] tuple of `(ApiStatus, errors, User?)` with the updated user: on any non-ok status the
  /// result is `null` ([onResponse] receives the status). The user selection never includes `tenvioPhone`.
  Future<StandardResponse<User>> save({
    /// The API token for authentication. Obtain via the `login` mutation on the GraphQL API.
    required String apiToken,

    /// The Layrz GraphQL API endpoint (e.g., `https://api.example.com/graphql`).
    required Uri uri,

    /// The identifier of the registered app.
    required String appId,

    /// Optional callback invoked with the [ApiStatus] of the response when the status is not ok.
    void Function(ApiStatus status)? onResponse,
  }) {
    return _tenvioMutateEntity<User>(
      logTag: 'TenvioDestinationSetup/save',
      operation: 'tenvioDestinationSetup',
      uri: uri,
      apiToken: apiToken,
      variables: [
        _tenvioAppIdVariable(appId),
        _tenvioDataVariable(inputType: 'TenvioDestinationSetupInput', value: toJson()),
      ],
      result: GqlField(name: 'result')
        ..add(GqlField(name: 'id'))
        ..add(GqlField(name: 'name'))
        ..add(GqlField(name: 'tenvioAddress'))
        ..add(GqlField(name: 'tenvioLatitude'))
        ..add(GqlField(name: 'tenvioLongitude'))
        ..add(GqlField(name: 'tenvioAddressIsPlusCode')),
      fromJson: User.fromJson,
      onResponse: onResponse,
    );
  }
  // coverage:ignore-end
}
