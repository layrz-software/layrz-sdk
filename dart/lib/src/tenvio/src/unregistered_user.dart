part of '../tenvio.dart';

/// Immutable destination of an order for a person that is not registered in Layrz.
///
/// Every field is optional in the backend. Use [TenvioUnregisteredUserInput] to create or update it.
@freezed
abstract class TenvioUnregisteredUser with _$TenvioUnregisteredUser {
  /// Private constructor used by the code generator.
  const TenvioUnregisteredUser._();

  /// Constructs an immutable [TenvioUnregisteredUser].
  const factory TenvioUnregisteredUser({
    /// [name] is the name of the customer.
    String? name,

    /// [phone] is the phone number of the customer.
    String? phone,

    /// [address] is the address of the customer.
    String? address,

    /// [latitude] is the latitude of the customer.
    double? latitude,

    /// [longitude] is the longitude of the customer.
    double? longitude,

    /// [email] is the email of the customer.
    String? email,

    /// [addressIsPlusCode] indicates if the [address] is a plus code.
    bool? addressIsPlusCode,

    /// [orders] is the list of orders linked to the customer.
    List<TenvioOrder>? orders,
  }) = _TenvioUnregisteredUser;

  /// Deserializes a [TenvioUnregisteredUser] from a JSON map.
  factory TenvioUnregisteredUser.fromJson(Map<String, dynamic> json) => _$TenvioUnregisteredUserFromJson(json);

  // coverage:ignore-start
  /// GraphQL fragment with the scalar fields of the backend `TenvioUnregisteredUser` type.
  ///
  /// The linked `orders` are not selected, the callers that need them add the field.
  static GqlFragment get fragment => GqlFragment(
    name: 'tenvioUnregisteredUserFragment',
    onType: 'TenvioUnregisteredUser',
    fields: [
      GqlField(name: 'name'),
      GqlField(name: 'address'),
      GqlField(name: 'phone'),
      GqlField(name: 'email'),
      GqlField(name: 'longitude'),
      GqlField(name: 'latitude'),
      GqlField(name: 'addressIsPlusCode'),
    ],
  );
  // coverage:ignore-end
}

/// Mutable input data for the [TenvioUnregisteredUser] destination of a [TenvioOrderInput].
///
/// It is serialized as the `TenvioUnregisteredUserInput` GraphQL input type.
@unfreezed
abstract class TenvioUnregisteredUserInput with _$TenvioUnregisteredUserInput {
  /// Private constructor used by the code generator.
  TenvioUnregisteredUserInput._();

  /// Constructs a mutable [TenvioUnregisteredUserInput].
  factory TenvioUnregisteredUserInput({
    /// [name] is the name of the customer. Defaults to an empty string.
    @Default('') String name,

    /// [phone] is the phone number of the customer.
    String? phone,

    /// [address] is the address of the customer.
    String? address,

    /// [latitude] is the latitude of the customer.
    double? latitude,

    /// [longitude] is the longitude of the customer.
    double? longitude,

    /// [email] is the email of the customer. Defaults to an empty string.
    @Default('') String email,

    /// [addressIsPlusCode] indicates if the [address] is a plus code. Defaults to `false`.
    @Default(false) bool addressIsPlusCode,
  }) = _TenvioUnregisteredUserInput;

  /// Deserializes a [TenvioUnregisteredUserInput] from a JSON map.
  factory TenvioUnregisteredUserInput.fromJson(Map<String, dynamic> json) =>
      _$TenvioUnregisteredUserInputFromJson(json);
}
