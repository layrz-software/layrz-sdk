part of '../tenvio.dart';

// coverage:ignore-start
/// Builds the required `appId` variable shared by every Tenvio operation.
GqlVariable _tenvioAppIdVariable(String appId) {
  return GqlVariable(name: 'appId', type: GqlVariableType.id, isRequired: true, value: appId);
}

/// Builds an `ID` variable named [name]. It is declared required when [isRequired] is true.
GqlVariable _tenvioIdVariable(String name, String? value, {bool isRequired = true}) {
  return GqlVariable(name: name, type: GqlVariableType.id, isRequired: isRequired, value: value);
}

/// Builds the optional `limit` and `offset` variables of the paginated queries.
List<GqlVariable> _tenvioPaginationVariables({int? limit, int? offset}) {
  return [
    GqlVariable(name: 'limit', type: GqlVariableType.int, value: limit),
    GqlVariable(name: 'offset', type: GqlVariableType.int, value: offset),
  ];
}

/// Builds the `data` variable of the `save` mutations, typed as the GraphQL input [inputType].
GqlVariable _tenvioDataVariable({required String inputType, required Map<String, dynamic> value}) {
  return GqlVariable(
    name: 'data',
    type: GqlVariableType.input(of: inputType),
    isRequired: true,
    value: value,
  );
}

/// Executes one Tenvio GraphQL operation and returns its [StandardResponse].
///
/// The field arguments are derived from [variables] (the argument name is the variable name). When [result] is
/// `null` the `result` field is not selected, which is required by the operations that have no `result`.
/// Authentication is carried solely via the connector's `Authorization` header built from [apiToken], an `apiToken`
/// variable is never sent. On a non-ok status [onResponse] is invoked and the result is `null`; on any exception the
/// status is [ApiStatus.internalError].
Future<StandardResponse<T>> _tenvioPerform<T>({
  required bool isMutation,
  required String logTag,
  required String operation,
  required Uri uri,
  required List<GqlVariable> variables,
  String? apiToken,
  GqlField? result,
  T Function(Object?)? decoder,
  void Function(ApiStatus status)? onResponse,
}) async {
  final connector = LayrzConnector(uri: uri, apiToken: apiToken);
  try {
    final field = GqlField(name: operation, args: {for (final variable in variables) variable.name: variable.name})
      ..add(GqlField(name: 'status'))
      ..add(GqlField(name: 'errors'));
    if (result != null) field.add(result);

    final ApiResponse<T, Map<String, dynamic>> response;
    if (isMutation) {
      response = await connector.mutate<T>(GqlMutation(variables: variables, name: operation)..add(field), decoder);
    } else {
      response = await connector.query<T>(GqlQuery(variables: variables, name: operation)..add(field), decoder);
    }

    if (response.status != ApiStatus.ok) {
      onResponse?.call(response.status);
      return (response.status, response.errors, null);
    }

    return (response.status, response.errors, response.result);
  } catch (e, stack) {
    Log.critical('layrz_sdk/Tenvio/$logTag(): General exception => $e\n$stack');
    return (ApiStatus.internalError, null, null);
  }
}

/// Runs a query that returns a list, an empty list is returned on any error.
Future<List<T>> _tenvioQueryList<T>({
  required String logTag,
  required String operation,
  required Uri uri,
  required String apiToken,
  required List<GqlVariable> variables,
  required GqlField result,
  required T Function(Map<String, dynamic> json) fromJson,
  void Function(ApiStatus status)? onResponse,
}) async {
  final (status, _, items) = await _tenvioPerform<List<T>>(
    isMutation: false,
    logTag: logTag,
    operation: operation,
    uri: uri,
    apiToken: apiToken,
    variables: variables,
    result: result,
    decoder: (json) => _tenvioDecodeList(json, fromJson),
    onResponse: onResponse,
  );
  return status == ApiStatus.ok ? items ?? [] : [];
}

/// Runs a query that returns a list and gives back its first element, `null` when there is none or on any error.
Future<T?> _tenvioQueryFirst<T>({
  required String logTag,
  required String operation,
  required Uri uri,
  required String apiToken,
  required List<GqlVariable> variables,
  required GqlField result,
  required T Function(Map<String, dynamic> json) fromJson,
  void Function(ApiStatus status)? onResponse,
}) async {
  final items = await _tenvioQueryList<T>(
    logTag: logTag,
    operation: operation,
    uri: uri,
    apiToken: apiToken,
    variables: variables,
    result: result,
    fromJson: fromJson,
    onResponse: onResponse,
  );
  return items.isEmpty ? null : items.first;
}

/// Runs a mutation that returns one entity and gives back the full [StandardResponse].
Future<StandardResponse<T>> _tenvioMutateEntity<T>({
  required String logTag,
  required String operation,
  required Uri uri,
  required String apiToken,
  required List<GqlVariable> variables,
  required GqlField result,
  required T Function(Map<String, dynamic> json) fromJson,
  void Function(ApiStatus status)? onResponse,
}) {
  return _tenvioPerform<T>(
    isMutation: true,
    logTag: logTag,
    operation: operation,
    uri: uri,
    apiToken: apiToken,
    variables: variables,
    result: result,
    decoder: (json) => fromJson(Map<String, dynamic>.from(json as Map)),
    onResponse: onResponse,
  );
}

/// Runs a mutation that has no `result` field. The third element of the response is `true` on success.
Future<StandardResponse<bool>> _tenvioMutateVoid({
  required String logTag,
  required String operation,
  required Uri uri,
  required String apiToken,
  required List<GqlVariable> variables,
  void Function(ApiStatus status)? onResponse,
}) async {
  final (status, errors, _) = await _tenvioPerform<Object?>(
    isMutation: true,
    logTag: logTag,
    operation: operation,
    uri: uri,
    apiToken: apiToken,
    variables: variables,
    onResponse: onResponse,
  );
  return (status, errors, status == ApiStatus.ok ? true : null);
}

/// Runs a delete mutation (no `result` field). Returns `true` when the server reports success.
Future<bool> _tenvioDelete({
  required String logTag,
  required String operation,
  required Uri uri,
  required String apiToken,
  required String appId,
  required List<String> ids,
  void Function(ApiStatus status)? onResponse,
}) async {
  final (status, _, _) = await _tenvioMutateVoid(
    logTag: logTag,
    operation: operation,
    uri: uri,
    apiToken: apiToken,
    variables: [
      GqlVariable(
        name: 'ids',
        type: GqlVariableType.list(of: GqlVariableType.id),
        isRequired: true,
        value: ids,
      ),
      _tenvioAppIdVariable(appId),
    ],
    onResponse: onResponse,
  );
  return status == ApiStatus.ok;
}

/// Runs a label mutation. The `result` is a base64 encoded PNG image, `null` on any error.
Future<String?> _tenvioGenerateLabel({
  required String logTag,
  required String operation,
  required Uri uri,
  required String apiToken,
  required String appId,
  required String idName,
  required String idValue,
  required LabelFormat format,
  void Function(ApiStatus status)? onResponse,
}) async {
  final (status, _, label) = await _tenvioPerform<String?>(
    isMutation: true,
    logTag: logTag,
    operation: operation,
    uri: uri,
    apiToken: apiToken,
    variables: [
      _tenvioIdVariable(idName, idValue),
      _tenvioAppIdVariable(appId),
      GqlVariable(
        name: 'format',
        type: GqlVariableType.enum_(of: 'LabelFormat'),
        isRequired: true,
        value: format.toJson(),
      ),
    ],
    result: GqlField(name: 'result'),
    decoder: (json) => json as String?,
    onResponse: onResponse,
  );
  return status == ApiStatus.ok ? label : null;
}
// coverage:ignore-end

/// Decodes a nested warehouse. It is `null` when [json] is `null` or when the warehouse has no `name`, which the backend
/// can answer and [Asset] does not accept. The sibling identifier field of the model is decoded on its own, so it is kept.
Asset? _tenvioWarehouseFromJson(Object? json) {
  if (json is! Map || json['name'] == null) return null;
  return Asset.fromJson(Map<String, dynamic>.from(json));
}

/// Decodes a GraphQL list of objects with [fromJson]. A `null` payload is an empty list.
List<T> _tenvioDecodeList<T>(Object? json, T Function(Map<String, dynamic> json) fromJson) {
  return [for (final element in json as List? ?? const []) fromJson(Map<String, dynamic>.from(element as Map))];
}
