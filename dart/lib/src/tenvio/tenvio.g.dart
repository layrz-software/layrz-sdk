// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'tenvio.dart';

// **************************************************************************
// JsonSerializableGenerator
// **************************************************************************

_TenvioCustomProperty _$TenvioCustomPropertyFromJson(
  Map<String, dynamic> json,
) => _TenvioCustomProperty(
  name: json['name'] as String,
  dataType: $enumDecode(
    _$TenvioPropertyDataTypeEnumMap,
    json['dataType'],
    unknownValue: TenvioPropertyDataType.string,
  ),
  isRequired: json['isRequired'] as bool? ?? false,
  choices:
      (json['choices'] as List<dynamic>?)?.map((e) => e as String).toList() ??
      const [],
  minValue: (json['minValue'] as num?)?.toDouble(),
  maxValue: (json['maxValue'] as num?)?.toDouble(),
  minLength: (json['minLength'] as num?)?.toInt(),
  maxLength: (json['maxLength'] as num?)?.toInt(),
  maxFileSize: (json['maxFileSize'] as num?)?.toInt(),
  defaultValue: const TenvioDynamicValueConverter().fromJson(
    json['defaultValue'],
  ),
);

Map<String, dynamic> _$TenvioCustomPropertyToJson(
  _TenvioCustomProperty instance,
) => <String, dynamic>{
  'name': instance.name,
  'dataType': instance.dataType.toJson(),
  'isRequired': instance.isRequired,
  'choices': instance.choices,
  'minValue': instance.minValue,
  'maxValue': instance.maxValue,
  'minLength': instance.minLength,
  'maxLength': instance.maxLength,
  'maxFileSize': instance.maxFileSize,
  'defaultValue': const TenvioDynamicValueConverter().toJson(
    instance.defaultValue,
  ),
};

const _$TenvioPropertyDataTypeEnumMap = {
  TenvioPropertyDataType.string: 'STRING',
  TenvioPropertyDataType.number: 'NUMBER',
  TenvioPropertyDataType.boolean: 'BOOLEAN',
  TenvioPropertyDataType.date: 'DATE',
  TenvioPropertyDataType.time: 'TIME',
  TenvioPropertyDataType.dateTime: 'DATETIME',
  TenvioPropertyDataType.choice: 'CHOICE',
  TenvioPropertyDataType.file: 'FILE',
  TenvioPropertyDataType.multipleChoices: 'MULTIPLE_CHOICES',
};

_TenvioCustomPropertyInput _$TenvioCustomPropertyInputFromJson(
  Map<String, dynamic> json,
) => _TenvioCustomPropertyInput(
  name: json['name'] as String? ?? '',
  dataType:
      $enumDecodeNullable(
        _$TenvioPropertyDataTypeEnumMap,
        json['dataType'],
        unknownValue: TenvioPropertyDataType.string,
      ) ??
      TenvioPropertyDataType.string,
  isRequired: json['isRequired'] as bool? ?? false,
  choices:
      (json['choices'] as List<dynamic>?)?.map((e) => e as String).toList() ??
      const [],
  minValue: (json['minValue'] as num?)?.toDouble(),
  maxValue: (json['maxValue'] as num?)?.toDouble(),
  minLength: (json['minLength'] as num?)?.toInt(),
  maxLength: (json['maxLength'] as num?)?.toInt(),
  maxFileSize: (json['maxFileSize'] as num?)?.toInt(),
  defaultValue: const TenvioDynamicValueConverter().fromJson(
    json['defaultValue'],
  ),
);

Map<String, dynamic> _$TenvioCustomPropertyInputToJson(
  _TenvioCustomPropertyInput instance,
) => <String, dynamic>{
  'name': instance.name,
  'dataType': instance.dataType.toJson(),
  'isRequired': instance.isRequired,
  'choices': instance.choices,
  'minValue': instance.minValue,
  'maxValue': instance.maxValue,
  'minLength': instance.minLength,
  'maxLength': instance.maxLength,
  'maxFileSize': instance.maxFileSize,
  'defaultValue': const TenvioDynamicValueConverter().toJson(
    instance.defaultValue,
  ),
};

_TenvioDestinationSetup _$TenvioDestinationSetupFromJson(
  Map<String, dynamic> json,
) => _TenvioDestinationSetup(
  address: json['address'] as String? ?? '',
  latitude: (json['latitude'] as num?)?.toDouble(),
  longitude: (json['longitude'] as num?)?.toDouble(),
  addressIsPlusCode: json['addressIsPlusCode'] as bool? ?? false,
);

Map<String, dynamic> _$TenvioDestinationSetupToJson(
  _TenvioDestinationSetup instance,
) => <String, dynamic>{
  'address': instance.address,
  'latitude': instance.latitude,
  'longitude': instance.longitude,
  'addressIsPlusCode': instance.addressIsPlusCode,
};

_TenvioDispatchGuide _$TenvioDispatchGuideFromJson(Map<String, dynamic> json) =>
    _TenvioDispatchGuide(
      id: json['id'] as String,
      ownerId: json['ownerId'] as String?,
      status: $enumDecode(
        _$TenvioDispatchGuideStatusEnumMap,
        json['status'],
        unknownValue: TenvioDispatchGuideStatus.unknown,
      ),
      qrCode: json['qrCode'] as String?,
      warehouse: json['warehouse'] == null
          ? null
          : Asset.fromJson(json['warehouse'] as Map<String, dynamic>),
      warehouseId: json['warehouseId'] as String?,
      driver: json['driver'] == null
          ? null
          : TenvioDriver.fromJson(json['driver'] as Map<String, dynamic>),
      driverId: json['driverId'] as String?,
      loader: json['loader'] == null
          ? null
          : User.fromJson(json['loader'] as Map<String, dynamic>),
      loaderId: json['loaderId'] as String?,
      packages:
          (json['packages'] as List<dynamic>?)
              ?.map((e) => TenvioPackage.fromJson(e as Map<String, dynamic>))
              .toList() ??
          const [],
      packagesIds:
          (json['packagesIds'] as List<dynamic>?)
              ?.map((e) => e as String)
              .toList() ??
          const [],
      hasRoute: json['hasRoute'] as bool? ?? false,
      route:
          (json['route'] as List<dynamic>?)?.map((e) => e as String).toList() ??
          const [],
      createdAt: const TimestampConverter().fromJson(json['createdAt'] as num),
      updatedAt: const TimestampConverter().fromJson(json['updatedAt'] as num),
    );

Map<String, dynamic> _$TenvioDispatchGuideToJson(
  _TenvioDispatchGuide instance,
) => <String, dynamic>{
  'id': instance.id,
  'ownerId': instance.ownerId,
  'status': instance.status.toJson(),
  'qrCode': instance.qrCode,
  'warehouse': instance.warehouse?.toJson(),
  'warehouseId': instance.warehouseId,
  'driver': instance.driver?.toJson(),
  'driverId': instance.driverId,
  'loader': instance.loader?.toJson(),
  'loaderId': instance.loaderId,
  'packages': instance.packages.map((e) => e.toJson()).toList(),
  'packagesIds': instance.packagesIds,
  'hasRoute': instance.hasRoute,
  'route': instance.route,
  'createdAt': const TimestampConverter().toJson(instance.createdAt),
  'updatedAt': const TimestampConverter().toJson(instance.updatedAt),
};

const _$TenvioDispatchGuideStatusEnumMap = {
  TenvioDispatchGuideStatus.draft: 'DRAFT',
  TenvioDispatchGuideStatus.pending: 'PENDING',
  TenvioDispatchGuideStatus.waitingLoad: 'WAITING_LOAD',
  TenvioDispatchGuideStatus.loading: 'LOADING',
  TenvioDispatchGuideStatus.waitingCheck: 'WAITING_CHECK',
  TenvioDispatchGuideStatus.checking: 'CHECKING',
  TenvioDispatchGuideStatus.done: 'DONE',
  TenvioDispatchGuideStatus.finished: 'FINISHED',
  TenvioDispatchGuideStatus.unknown: 'UNKNOWN',
};

_TenvioDispatchGuideInput _$TenvioDispatchGuideInputFromJson(
  Map<String, dynamic> json,
) => _TenvioDispatchGuideInput(
  id: json['id'] as String?,
  driverId: json['driverId'] as String?,
  loaderId: json['loaderId'] as String?,
  hasRoute: json['hasRoute'] as bool? ?? false,
  route:
      (json['route'] as List<dynamic>?)?.map((e) => e as String).toList() ??
      const [],
  packagesIds:
      (json['packagesIds'] as List<dynamic>?)
          ?.map((e) => e as String)
          .toList() ??
      const [],
);

Map<String, dynamic> _$TenvioDispatchGuideInputToJson(
  _TenvioDispatchGuideInput instance,
) => <String, dynamic>{
  'id': instance.id,
  'driverId': instance.driverId,
  'loaderId': instance.loaderId,
  'hasRoute': instance.hasRoute,
  'route': instance.route,
  'packagesIds': instance.packagesIds,
};

_TenvioDriver _$TenvioDriverFromJson(Map<String, dynamic> json) =>
    _TenvioDriver(
      id: json['id'] as String,
      name: json['name'] as String?,
      email: json['email'] as String?,
      username: json['username'] as String?,
      createdAt: const TimestampOrNullConverter().fromJson(
        json['createdAt'] as num?,
      ),
      updatedAt: const TimestampOrNullConverter().fromJson(
        json['updatedAt'] as num?,
      ),
      telemetry: json['telemetry'] == null
          ? null
          : DeviceTelemetry.fromJson(json['telemetry'] as Map<String, dynamic>),
      maskedDeviceId: json['maskedDeviceId'] as String?,
      app: json['app'] == null
          ? null
          : RegisteredApp.fromJson(json['app'] as Map<String, dynamic>),
      mqttToken: json['mqttToken'] as String?,
      token: json['token'] == null
          ? null
          : Token.fromJson(json['token'] as Map<String, dynamic>),
      originalId: json['originalId'] as String?,
    );

Map<String, dynamic> _$TenvioDriverToJson(_TenvioDriver instance) =>
    <String, dynamic>{
      'id': instance.id,
      'name': instance.name,
      'email': instance.email,
      'username': instance.username,
      'createdAt': const TimestampOrNullConverter().toJson(instance.createdAt),
      'updatedAt': const TimestampOrNullConverter().toJson(instance.updatedAt),
      'telemetry': instance.telemetry?.toJson(),
      'maskedDeviceId': instance.maskedDeviceId,
      'app': instance.app?.toJson(),
      'mqttToken': instance.mqttToken,
      'token': instance.token?.toJson(),
      'originalId': instance.originalId,
    };

_TenvioDriverInput _$TenvioDriverInputFromJson(Map<String, dynamic> json) =>
    _TenvioDriverInput(
      id: json['id'] as String?,
      name: json['name'] as String? ?? '',
      email: json['email'] as String? ?? '',
      username: json['username'] as String? ?? '',
    );

Map<String, dynamic> _$TenvioDriverInputToJson(_TenvioDriverInput instance) =>
    <String, dynamic>{
      'id': instance.id,
      'name': instance.name,
      'email': instance.email,
      'username': instance.username,
    };

_TenvioHomeDriverItem _$TenvioHomeDriverItemFromJson(
  Map<String, dynamic> json,
) => _TenvioHomeDriverItem(
  warehouseId: json['warehouseId'] as String?,
  warehouse: json['warehouse'] == null
      ? null
      : Asset.fromJson(json['warehouse'] as Map<String, dynamic>),
  dispatchGuides:
      (json['dispatchGuides'] as List<dynamic>?)
          ?.map(
            (e) =>
                TenvioHomeDispatchGuideItem.fromJson(e as Map<String, dynamic>),
          )
          .toList() ??
      const [],
);

Map<String, dynamic> _$TenvioHomeDriverItemToJson(
  _TenvioHomeDriverItem instance,
) => <String, dynamic>{
  'warehouseId': instance.warehouseId,
  'warehouse': instance.warehouse?.toJson(),
  'dispatchGuides': instance.dispatchGuides.map((e) => e.toJson()).toList(),
};

_TenvioHomeDispatchGuideItem _$TenvioHomeDispatchGuideItemFromJson(
  Map<String, dynamic> json,
) => _TenvioHomeDispatchGuideItem(
  containsHighPriority: json['containsHighPriority'] as bool? ?? false,
  packagesCount: (json['packagesCount'] as num?)?.toInt(),
  destinationsCount: (json['destinationsCount'] as num?)?.toInt(),
  updatedAt: const TimestampOrNullConverter().fromJson(
    json['updatedAt'] as num?,
  ),
  dispatchGuideId: json['dispatchGuideId'] as String?,
);

Map<String, dynamic> _$TenvioHomeDispatchGuideItemToJson(
  _TenvioHomeDispatchGuideItem instance,
) => <String, dynamic>{
  'containsHighPriority': instance.containsHighPriority,
  'packagesCount': instance.packagesCount,
  'destinationsCount': instance.destinationsCount,
  'updatedAt': const TimestampOrNullConverter().toJson(instance.updatedAt),
  'dispatchGuideId': instance.dispatchGuideId,
};

_TenvioItem _$TenvioItemFromJson(Map<String, dynamic> json) => _TenvioItem(
  id: json['id'] as String,
  matrixId: json['matrixId'] as String?,
  matrix: json['matrix'] == null
      ? null
      : TenvioMatrixItem.fromJson(json['matrix'] as Map<String, dynamic>),
  location: $enumDecodeNullable(
    _$TenvioItemLocationEnumMap,
    json['location'],
    unknownValue: TenvioItemLocation.unknown,
  ),
  status: _tenvioItemStatusFromJson(json['status'] as String?),
  address: json['address'] as String?,
  pickupDate: const TimestampOrNullConverter().fromJson(
    json['pickupDate'] as num?,
  ),
  customProperties: const DynamicMapConverterNullable().fromJson(
    json['customProperties'],
  ),
  warehouse: json['warehouse'] == null
      ? null
      : Asset.fromJson(json['warehouse'] as Map<String, dynamic>),
  warehouseId: json['warehouseId'] as String?,
  packageId: json['packageId'] as String?,
  package: json['package'] == null
      ? null
      : TenvioPackage.fromJson(json['package'] as Map<String, dynamic>),
  orderId: json['orderId'] as String?,
  order: json['order'] == null
      ? null
      : TenvioOrder.fromJson(json['order'] as Map<String, dynamic>),
  createdAt: const TimestampOrNullConverter().fromJson(
    json['createdAt'] as num?,
  ),
  updatedAt: const TimestampOrNullConverter().fromJson(
    json['updatedAt'] as num?,
  ),
);

Map<String, dynamic> _$TenvioItemToJson(
  _TenvioItem instance,
) => <String, dynamic>{
  'id': instance.id,
  'matrixId': instance.matrixId,
  'matrix': instance.matrix?.toJson(),
  'location': instance.location?.toJson(),
  'status': instance.status?.toJson(),
  'address': instance.address,
  'pickupDate': const TimestampOrNullConverter().toJson(instance.pickupDate),
  'customProperties': const DynamicMapConverterNullable().toJson(
    instance.customProperties,
  ),
  'warehouse': instance.warehouse?.toJson(),
  'warehouseId': instance.warehouseId,
  'packageId': instance.packageId,
  'package': instance.package?.toJson(),
  'orderId': instance.orderId,
  'order': instance.order?.toJson(),
  'createdAt': const TimestampOrNullConverter().toJson(instance.createdAt),
  'updatedAt': const TimestampOrNullConverter().toJson(instance.updatedAt),
};

const _$TenvioItemLocationEnumMap = {
  TenvioItemLocation.inWarehouse: 'IN_WAREHOUSE',
  TenvioItemLocation.atCustomer: 'AT_CUSTOMER',
  TenvioItemLocation.dispatched: 'DISPATCHED',
  TenvioItemLocation.inPackage: 'IN_PACKAGE',
  TenvioItemLocation.unknown: 'UNKNOWN',
};

_TenvioItemInput _$TenvioItemInputFromJson(Map<String, dynamic> json) =>
    _TenvioItemInput(
      id: json['id'] as String?,
      matrixId: json['matrixId'] as String?,
      location:
          $enumDecodeNullable(
            _$TenvioItemLocationEnumMap,
            json['location'],
            unknownValue: TenvioItemLocation.unknown,
          ) ??
          TenvioItemLocation.inWarehouse,
      address: json['address'] as String?,
      pickupDate: const TimestampOrNullConverter().fromJson(
        json['pickupDate'] as num?,
      ),
      customProperties: json['customProperties'] == null
          ? const {}
          : const DynamicMapConverter().fromJson(json['customProperties']),
      warehouseId: json['warehouseId'] as String?,
    );

Map<String, dynamic> _$TenvioItemInputToJson(
  _TenvioItemInput instance,
) => <String, dynamic>{
  'id': instance.id,
  'matrixId': instance.matrixId,
  'location': ?_tenvioItemLocationToWire(instance.location),
  'address': instance.address,
  'pickupDate': const TimestampOrNullConverter().toJson(instance.pickupDate),
  'customProperties': const DynamicMapConverter().toJson(
    instance.customProperties,
  ),
  'warehouseId': instance.warehouseId,
};

_TenvioBulkInput _$TenvioBulkInputFromJson(Map<String, dynamic> json) =>
    _TenvioBulkInput(
      customProperties: json['customProperties'] == null
          ? const {}
          : const DynamicMapConverter().fromJson(json['customProperties']),
      matrixId: json['matrixId'] as String?,
      quantity: (json['quantity'] as num?)?.toInt(),
      warehouseId: json['warehouseId'] as String?,
    );

Map<String, dynamic> _$TenvioBulkInputToJson(_TenvioBulkInput instance) =>
    <String, dynamic>{
      'customProperties': const DynamicMapConverter().toJson(
        instance.customProperties,
      ),
      'matrixId': instance.matrixId,
      'quantity': instance.quantity,
      'warehouseId': instance.warehouseId,
    };

_TenvioItemQuantity _$TenvioItemQuantityFromJson(Map<String, dynamic> json) =>
    _TenvioItemQuantity(
      quantity: (json['quantity'] as num?)?.toInt(),
      loadedQuantity: (json['loadedQuantity'] as num?)?.toInt(),
      matrixId: json['matrixId'] as String?,
      matrix: json['matrix'] == null
          ? null
          : TenvioMatrixItem.fromJson(json['matrix'] as Map<String, dynamic>),
      orderId: json['orderId'] as String?,
      order: json['order'] == null
          ? null
          : TenvioOrder.fromJson(json['order'] as Map<String, dynamic>),
    );

Map<String, dynamic> _$TenvioItemQuantityToJson(_TenvioItemQuantity instance) =>
    <String, dynamic>{
      'quantity': instance.quantity,
      'loadedQuantity': instance.loadedQuantity,
      'matrixId': instance.matrixId,
      'matrix': instance.matrix?.toJson(),
      'orderId': instance.orderId,
      'order': instance.order?.toJson(),
    };

_TenvioItemQuantityInput _$TenvioItemQuantityInputFromJson(
  Map<String, dynamic> json,
) => _TenvioItemQuantityInput(
  quantity: (json['quantity'] as num?)?.toInt() ?? 0,
  matrixId: json['matrixId'] as String?,
);

Map<String, dynamic> _$TenvioItemQuantityInputToJson(
  _TenvioItemQuantityInput instance,
) => <String, dynamic>{
  'quantity': instance.quantity,
  'matrixId': instance.matrixId,
};

_TenvioMatrixItem _$TenvioMatrixItemFromJson(Map<String, dynamic> json) =>
    _TenvioMatrixItem(
      id: json['id'] as String,
      name: json['name'] as String,
      image: json['image'] as String?,
      code: json['code'] as String?,
      qrCode: json['qrCode'] as String?,
      weight: (json['weight'] as num?)?.toDouble(),
      width: (json['width'] as num?)?.toDouble(),
      height: (json['height'] as num?)?.toDouble(),
      customProperties: (json['customProperties'] as List<dynamic>?)
          ?.map((e) => TenvioCustomProperty.fromJson(e as Map<String, dynamic>))
          .toList(),
      createdAt: const TimestampOrNullConverter().fromJson(
        json['createdAt'] as num?,
      ),
      updatedAt: const TimestampOrNullConverter().fromJson(
        json['updatedAt'] as num?,
      ),
      items: (json['items'] as List<dynamic>?)
          ?.map((e) => TenvioItem.fromJson(e as Map<String, dynamic>))
          .toList(),
      orders: (json['orders'] as List<dynamic>?)
          ?.map((e) => TenvioItemQuantity.fromJson(e as Map<String, dynamic>))
          .toList(),
      totalOrdered: (json['totalOrdered'] as num?)?.toInt(),
    );

Map<String, dynamic> _$TenvioMatrixItemToJson(_TenvioMatrixItem instance) =>
    <String, dynamic>{
      'id': instance.id,
      'name': instance.name,
      'image': instance.image,
      'code': instance.code,
      'qrCode': instance.qrCode,
      'weight': instance.weight,
      'width': instance.width,
      'height': instance.height,
      'customProperties': instance.customProperties
          ?.map((e) => e.toJson())
          .toList(),
      'createdAt': const TimestampOrNullConverter().toJson(instance.createdAt),
      'updatedAt': const TimestampOrNullConverter().toJson(instance.updatedAt),
      'items': instance.items?.map((e) => e.toJson()).toList(),
      'orders': instance.orders?.map((e) => e.toJson()).toList(),
      'totalOrdered': instance.totalOrdered,
    };

_TenvioMatrixItemInput _$TenvioMatrixItemInputFromJson(
  Map<String, dynamic> json,
) => _TenvioMatrixItemInput(
  id: json['id'] as String?,
  name: json['name'] as String? ?? '',
  image: json['image'] as String?,
  code: json['code'] as String? ?? '',
  weight: (json['weight'] as num?)?.toDouble(),
  width: (json['width'] as num?)?.toDouble(),
  height: (json['height'] as num?)?.toDouble(),
  customProperties:
      (json['customProperties'] as List<dynamic>?)
          ?.map(
            (e) =>
                TenvioCustomPropertyInput.fromJson(e as Map<String, dynamic>),
          )
          .toList() ??
      const [],
);

Map<String, dynamic> _$TenvioMatrixItemInputToJson(
  _TenvioMatrixItemInput instance,
) => <String, dynamic>{
  'id': instance.id,
  'name': instance.name,
  'image': instance.image,
  'code': instance.code,
  'weight': instance.weight,
  'width': instance.width,
  'height': instance.height,
  'customProperties': instance.customProperties.map((e) => e.toJson()).toList(),
};

_TenvioMonitorAccess _$TenvioMonitorAccessFromJson(Map<String, dynamic> json) =>
    _TenvioMonitorAccess(
      reception: json['reception'] as bool? ?? false,
      warehouse: json['warehouse'] as bool? ?? false,
      dispatch: json['dispatch'] as bool? ?? false,
    );

Map<String, dynamic> _$TenvioMonitorAccessToJson(
  _TenvioMonitorAccess instance,
) => <String, dynamic>{
  'reception': instance.reception,
  'warehouse': instance.warehouse,
  'dispatch': instance.dispatch,
};

_TenvioMonitorAccessInput _$TenvioMonitorAccessInputFromJson(
  Map<String, dynamic> json,
) => _TenvioMonitorAccessInput(
  reception: json['reception'] as bool? ?? false,
  warehouse: json['warehouse'] as bool? ?? false,
  dispatch: json['dispatch'] as bool? ?? false,
);

Map<String, dynamic> _$TenvioMonitorAccessInputToJson(
  _TenvioMonitorAccessInput instance,
) => <String, dynamic>{
  'reception': instance.reception,
  'warehouse': instance.warehouse,
  'dispatch': instance.dispatch,
};

_TenvioOrder _$TenvioOrderFromJson(Map<String, dynamic> json) => _TenvioOrder(
  id: json['id'] as String,
  ownerId: json['ownerId'] as String,
  warehouse: json['warehouse'] == null
      ? null
      : Asset.fromJson(json['warehouse'] as Map<String, dynamic>),
  warehouseId: json['warehouseId'] as String?,
  qrCode: json['qrCode'] as String?,
  status: $enumDecode(
    _$TenvioOrderStatusEnumMap,
    json['status'],
    unknownValue: TenvioOrderStatus.unknown,
  ),
  destinationType: _tenvioDestinationTypeFromJson(
    json['destinationType'] as String?,
  ),
  destinationWarehouse: json['destinationWarehouse'] == null
      ? null
      : Asset.fromJson(json['destinationWarehouse'] as Map<String, dynamic>),
  destinationWarehouseId: json['destinationWarehouseId'] as String?,
  destinationUser: json['destinationUser'] == null
      ? null
      : User.fromJson(json['destinationUser'] as Map<String, dynamic>),
  destinationUserId: json['destinationUserId'] as String?,
  destinationUnregistered: json['destinationUnregistered'] == null
      ? null
      : TenvioUnregisteredUser.fromJson(
          json['destinationUnregistered'] as Map<String, dynamic>,
        ),
  notes:
      (json['notes'] as List<dynamic>?)?.map((e) => e as String).toList() ??
      const [],
  requiresPhotos: json['requiresPhotos'] as bool?,
  highPriority: json['highPriority'] as bool?,
  packers: (json['packers'] as List<dynamic>?)
      ?.map((e) => User.fromJson(e as Map<String, dynamic>))
      .toList(),
  packersIds: (json['packersIds'] as List<dynamic>?)
      ?.map((e) => e as String)
      .toList(),
  itemQuantities: (json['itemQuantities'] as List<dynamic>?)
      ?.map((e) => TenvioItemQuantity.fromJson(e as Map<String, dynamic>))
      .toList(),
  items: (json['items'] as List<dynamic>?)
      ?.map((e) => TenvioItem.fromJson(e as Map<String, dynamic>))
      .toList(),
  itemsIds: (json['itemsIds'] as List<dynamic>?)
      ?.map((e) => e as String)
      .toList(),
  statusPhotos: (json['statusPhotos'] as List<dynamic>?)
      ?.map((e) => TenvioOrderPhotos.fromJson(e as Map<String, dynamic>))
      .toList(),
  createdAt: const TimestampOrNullConverter().fromJson(
    json['createdAt'] as num?,
  ),
  updatedAt: const TimestampOrNullConverter().fromJson(
    json['updatedAt'] as num?,
  ),
);

Map<String, dynamic> _$TenvioOrderToJson(
  _TenvioOrder instance,
) => <String, dynamic>{
  'id': instance.id,
  'ownerId': instance.ownerId,
  'warehouse': instance.warehouse?.toJson(),
  'warehouseId': instance.warehouseId,
  'qrCode': instance.qrCode,
  'status': instance.status.toJson(),
  'destinationType': instance.destinationType?.toJson(),
  'destinationWarehouse': instance.destinationWarehouse?.toJson(),
  'destinationWarehouseId': instance.destinationWarehouseId,
  'destinationUser': instance.destinationUser?.toJson(),
  'destinationUserId': instance.destinationUserId,
  'destinationUnregistered': instance.destinationUnregistered?.toJson(),
  'notes': instance.notes,
  'requiresPhotos': instance.requiresPhotos,
  'highPriority': instance.highPriority,
  'packers': instance.packers?.map((e) => e.toJson()).toList(),
  'packersIds': instance.packersIds,
  'itemQuantities': instance.itemQuantities?.map((e) => e.toJson()).toList(),
  'items': instance.items?.map((e) => e.toJson()).toList(),
  'itemsIds': instance.itemsIds,
  'statusPhotos': instance.statusPhotos?.map((e) => e.toJson()).toList(),
  'createdAt': const TimestampOrNullConverter().toJson(instance.createdAt),
  'updatedAt': const TimestampOrNullConverter().toJson(instance.updatedAt),
};

const _$TenvioOrderStatusEnumMap = {
  TenvioOrderStatus.draft: 'DRAFT',
  TenvioOrderStatus.pending: 'PENDING',
  TenvioOrderStatus.processing: 'PROCESSING',
  TenvioOrderStatus.finished: 'FINISHED',
  TenvioOrderStatus.unknown: 'UNKNOWN',
};

_TenvioOrderInput _$TenvioOrderInputFromJson(Map<String, dynamic> json) =>
    _TenvioOrderInput(
      id: json['id'] as String?,
      warehouseId: json['warehouseId'] as String?,
      status:
          $enumDecodeNullable(
            _$TenvioOrderStatusEnumMap,
            json['status'],
            unknownValue: TenvioOrderStatus.unknown,
          ) ??
          TenvioOrderStatus.draft,
      destinationType: _tenvioDestinationTypeFromJson(
        json['destinationType'] as String?,
      ),
      destinationWarehouseId: json['destinationWarehouseId'] as String?,
      destinationUserId: json['destinationUserId'] as String?,
      destinationUnregistered: json['destinationUnregistered'] == null
          ? null
          : TenvioUnregisteredUserInput.fromJson(
              json['destinationUnregistered'] as Map<String, dynamic>,
            ),
      notes:
          (json['notes'] as List<dynamic>?)?.map((e) => e as String).toList() ??
          const [],
      requiresPhotos: json['requiresPhotos'] as bool? ?? false,
      highPriority: json['highPriority'] as bool? ?? false,
      packersIds:
          (json['packersIds'] as List<dynamic>?)
              ?.map((e) => e as String)
              .toList() ??
          const [],
      itemQuantities:
          (json['itemQuantities'] as List<dynamic>?)
              ?.map(
                (e) =>
                    TenvioItemQuantityInput.fromJson(e as Map<String, dynamic>),
              )
              .toList() ??
          const [],
    );

Map<String, dynamic> _$TenvioOrderInputToJson(_TenvioOrderInput instance) =>
    <String, dynamic>{
      'id': instance.id,
      'warehouseId': instance.warehouseId,
      'status': ?_tenvioOrderStatusToWire(instance.status),
      'destinationType': instance.destinationType?.toJson(),
      'destinationWarehouseId': instance.destinationWarehouseId,
      'destinationUserId': instance.destinationUserId,
      'destinationUnregistered': instance.destinationUnregistered?.toJson(),
      'notes': instance.notes,
      'requiresPhotos': instance.requiresPhotos,
      'highPriority': instance.highPriority,
      'packersIds': instance.packersIds,
      'itemQuantities': instance.itemQuantities.map((e) => e.toJson()).toList(),
    };

_TenvioOrderPhotos _$TenvioOrderPhotosFromJson(Map<String, dynamic> json) =>
    _TenvioOrderPhotos(
      status: json['status'] as String?,
      urls:
          (json['urls'] as List<dynamic>?)?.map((e) => e as String).toList() ??
          const [],
      packageId: json['packageId'] as String?,
      package: json['package'] == null
          ? null
          : TenvioPackage.fromJson(json['package'] as Map<String, dynamic>),
    );

Map<String, dynamic> _$TenvioOrderPhotosToJson(_TenvioOrderPhotos instance) =>
    <String, dynamic>{
      'status': instance.status,
      'urls': instance.urls,
      'packageId': instance.packageId,
      'package': instance.package?.toJson(),
    };

_TenvioPackage _$TenvioPackageFromJson(
  Map<String, dynamic> json,
) => _TenvioPackage(
  id: json['id'] as String,
  trackingId: json['trackingId'] as String,
  orderId: json['orderId'] as String?,
  order: json['order'] == null
      ? null
      : TenvioOrder.fromJson(json['order'] as Map<String, dynamic>),
  warehouseId: json['warehouseId'] as String?,
  warehouse: json['warehouse'] == null
      ? null
      : Asset.fromJson(json['warehouse'] as Map<String, dynamic>),
  qrCode: json['qrCode'] as String?,
  items: (json['items'] as List<dynamic>?)
      ?.map((e) => TenvioPackageQuantity.fromJson(e as Map<String, dynamic>))
      .toList(),
  totalItems: (json['totalItems'] as num?)?.toInt(),
  destinationType: _tenvioDestinationTypeFromJson(
    json['destinationType'] as String?,
  ),
  destinationWarehouse: json['destinationWarehouse'] == null
      ? null
      : Asset.fromJson(json['destinationWarehouse'] as Map<String, dynamic>),
  destinationWarehouseId: json['destinationWarehouseId'] as String?,
  destinationUser: json['destinationUser'] == null
      ? null
      : User.fromJson(json['destinationUser'] as Map<String, dynamic>),
  destinationUserId: json['destinationUserId'] as String?,
  destinationUnregistered: json['destinationUnregistered'] == null
      ? null
      : TenvioUnregisteredUser.fromJson(
          json['destinationUnregistered'] as Map<String, dynamic>,
        ),
  status: $enumDecode(
    _$TenvioPackageStatusEnumMap,
    json['status'],
    unknownValue: TenvioPackageStatus.unknown,
  ),
  dropOffFailedReason: json['dropOffFailedReason'] as String?,
  packers: (json['packers'] as List<dynamic>?)
      ?.map((e) => User.fromJson(e as Map<String, dynamic>))
      .toList(),
  packersIds: (json['packersIds'] as List<dynamic>?)
      ?.map((e) => e as String)
      .toList(),
  driver: json['driver'] == null
      ? null
      : User.fromJson(json['driver'] as Map<String, dynamic>),
  driverId: json['driverId'] as String?,
  appId: json['appId'] as String?,
  createdAt: const TimestampConverter().fromJson(json['createdAt'] as num),
  updatedAt: const TimestampConverter().fromJson(json['updatedAt'] as num),
  isCurrent: json['isCurrent'] as bool? ?? false,
  history: (json['history'] as List<dynamic>?)
      ?.map((e) => TenvioPackageHistory.fromJson(e as Map<String, dynamic>))
      .toList(),
  requiresPhotos: json['requiresPhotos'] as bool? ?? false,
  signature: json['signature'] as String?,
);

Map<String, dynamic> _$TenvioPackageToJson(_TenvioPackage instance) =>
    <String, dynamic>{
      'id': instance.id,
      'trackingId': instance.trackingId,
      'orderId': instance.orderId,
      'order': instance.order?.toJson(),
      'warehouseId': instance.warehouseId,
      'warehouse': instance.warehouse?.toJson(),
      'qrCode': instance.qrCode,
      'items': instance.items?.map((e) => e.toJson()).toList(),
      'totalItems': instance.totalItems,
      'destinationType': instance.destinationType?.toJson(),
      'destinationWarehouse': instance.destinationWarehouse?.toJson(),
      'destinationWarehouseId': instance.destinationWarehouseId,
      'destinationUser': instance.destinationUser?.toJson(),
      'destinationUserId': instance.destinationUserId,
      'destinationUnregistered': instance.destinationUnregistered?.toJson(),
      'status': instance.status.toJson(),
      'dropOffFailedReason': instance.dropOffFailedReason,
      'packers': instance.packers?.map((e) => e.toJson()).toList(),
      'packersIds': instance.packersIds,
      'driver': instance.driver?.toJson(),
      'driverId': instance.driverId,
      'appId': instance.appId,
      'createdAt': const TimestampConverter().toJson(instance.createdAt),
      'updatedAt': const TimestampConverter().toJson(instance.updatedAt),
      'isCurrent': instance.isCurrent,
      'history': instance.history?.map((e) => e.toJson()).toList(),
      'requiresPhotos': instance.requiresPhotos,
      'signature': instance.signature,
    };

const _$TenvioPackageStatusEnumMap = {
  TenvioPackageStatus.pending: 'PENDING',
  TenvioPackageStatus.packaging: 'PACKAGING',
  TenvioPackageStatus.closed: 'CLOSED',
  TenvioPackageStatus.loading: 'LOADING',
  TenvioPackageStatus.waitingCheck: 'WAITING_CHECK',
  TenvioPackageStatus.waitingDeparture: 'WAITING_DEPARTURE',
  TenvioPackageStatus.transit: 'IN_TRANSIT',
  TenvioPackageStatus.arrivingSoon: 'ARRIVING_SOON',
  TenvioPackageStatus.delivered: 'DELIVERED',
  TenvioPackageStatus.dropoffFailed: 'DROP_OFF_FAILED',
  TenvioPackageStatus.returned: 'RETURNED',
  TenvioPackageStatus.unknown: 'UNKNOWN',
};

_TenvioPackageHistory _$TenvioPackageHistoryFromJson(
  Map<String, dynamic> json,
) => _TenvioPackageHistory(
  status: $enumDecode(
    _$TenvioPackageStatusEnumMap,
    json['status'],
    unknownValue: TenvioPackageStatus.unknown,
  ),
  latitude: (json['latitude'] as num?)?.toDouble(),
  longitude: (json['longitude'] as num?)?.toDouble(),
  updatedAt: const TimestampConverter().fromJson(json['updatedAt'] as num),
  madeBy: json['madeBy'] == null
      ? null
      : User.fromJson(json['madeBy'] as Map<String, dynamic>),
  madeById: json['madeById'] as String?,
  images: (json['images'] as List<dynamic>?)?.map((e) => e as String).toList(),
);

Map<String, dynamic> _$TenvioPackageHistoryToJson(
  _TenvioPackageHistory instance,
) => <String, dynamic>{
  'status': instance.status.toJson(),
  'latitude': instance.latitude,
  'longitude': instance.longitude,
  'updatedAt': const TimestampConverter().toJson(instance.updatedAt),
  'madeBy': instance.madeBy?.toJson(),
  'madeById': instance.madeById,
  'images': instance.images,
};

_TenvioPackageQuantity _$TenvioPackageQuantityFromJson(
  Map<String, dynamic> json,
) => _TenvioPackageQuantity(
  matrixId: json['matrixId'] as String,
  matrix: json['matrix'] == null
      ? null
      : TenvioMatrixItem.fromJson(json['matrix'] as Map<String, dynamic>),
  quantity: (json['quantity'] as num).toInt(),
);

Map<String, dynamic> _$TenvioPackageQuantityToJson(
  _TenvioPackageQuantity instance,
) => <String, dynamic>{
  'matrixId': instance.matrixId,
  'matrix': instance.matrix?.toJson(),
  'quantity': instance.quantity,
};

_TenvioRoute _$TenvioRouteFromJson(Map<String, dynamic> json) => _TenvioRoute(
  eta: (json['eta'] as num?)?.toDouble(),
  route:
      (json['route'] as List<dynamic>?)?.map((e) => e as String).toList() ??
      const [],
);

Map<String, dynamic> _$TenvioRouteToJson(_TenvioRoute instance) =>
    <String, dynamic>{'eta': instance.eta, 'route': instance.route};

_TrackedTenvioPackage _$TrackedTenvioPackageFromJson(
  Map<String, dynamic> json,
) => _TrackedTenvioPackage(
  id: json['id'] as String?,
  trackingId: json['trackingId'] as String,
  status: $enumDecode(
    _$TenvioPackageStatusEnumMap,
    json['status'],
    unknownValue: TenvioPackageStatus.unknown,
  ),
  driverName: json['driverName'] as String?,
  latitude: (json['latitude'] as num?)?.toDouble(),
  longitude: (json['longitude'] as num?)?.toDouble(),
  destinationLatitude: (json['destinationLatitude'] as num?)?.toDouble(),
  destinationLongitude: (json['destinationLongitude'] as num?)?.toDouble(),
  history:
      (json['history'] as List<dynamic>?)
          ?.map((e) => TenvioPackageHistory.fromJson(e as Map<String, dynamic>))
          .toList() ??
      const [],
  updatedAt: const TimestampConverter().fromJson(json['updatedAt'] as num),
);

Map<String, dynamic> _$TrackedTenvioPackageToJson(
  _TrackedTenvioPackage instance,
) => <String, dynamic>{
  'id': instance.id,
  'trackingId': instance.trackingId,
  'status': instance.status.toJson(),
  'driverName': instance.driverName,
  'latitude': instance.latitude,
  'longitude': instance.longitude,
  'destinationLatitude': instance.destinationLatitude,
  'destinationLongitude': instance.destinationLongitude,
  'history': instance.history.map((e) => e.toJson()).toList(),
  'updatedAt': const TimestampConverter().toJson(instance.updatedAt),
};

_TenvioUnregisteredUser _$TenvioUnregisteredUserFromJson(
  Map<String, dynamic> json,
) => _TenvioUnregisteredUser(
  name: json['name'] as String?,
  phone: json['phone'] as String?,
  address: json['address'] as String?,
  latitude: (json['latitude'] as num?)?.toDouble(),
  longitude: (json['longitude'] as num?)?.toDouble(),
  email: json['email'] as String?,
  addressIsPlusCode: json['addressIsPlusCode'] as bool?,
  orders: (json['orders'] as List<dynamic>?)
      ?.map((e) => TenvioOrder.fromJson(e as Map<String, dynamic>))
      .toList(),
);

Map<String, dynamic> _$TenvioUnregisteredUserToJson(
  _TenvioUnregisteredUser instance,
) => <String, dynamic>{
  'name': instance.name,
  'phone': instance.phone,
  'address': instance.address,
  'latitude': instance.latitude,
  'longitude': instance.longitude,
  'email': instance.email,
  'addressIsPlusCode': instance.addressIsPlusCode,
  'orders': instance.orders?.map((e) => e.toJson()).toList(),
};

_TenvioUnregisteredUserInput _$TenvioUnregisteredUserInputFromJson(
  Map<String, dynamic> json,
) => _TenvioUnregisteredUserInput(
  name: json['name'] as String? ?? '',
  phone: json['phone'] as String?,
  address: json['address'] as String?,
  latitude: (json['latitude'] as num?)?.toDouble(),
  longitude: (json['longitude'] as num?)?.toDouble(),
  email: json['email'] as String? ?? '',
  addressIsPlusCode: json['addressIsPlusCode'] as bool? ?? false,
);

Map<String, dynamic> _$TenvioUnregisteredUserInputToJson(
  _TenvioUnregisteredUserInput instance,
) => <String, dynamic>{
  'name': instance.name,
  'phone': instance.phone,
  'address': instance.address,
  'latitude': instance.latitude,
  'longitude': instance.longitude,
  'email': instance.email,
  'addressIsPlusCode': instance.addressIsPlusCode,
};

const _$TenvioDestinationTypeEnumMap = {
  TenvioDestinationType.warehouse: 'TENVIO_WAREHOUSE',
  TenvioDestinationType.user: 'TENVIO_USER',
  TenvioDestinationType.unregisteredUser: 'UNREGISTERED_USER',
};

const _$TenvioItemStatusEnumMap = {
  TenvioItemStatus.available: 'AVAILABLE',
  TenvioItemStatus.reserved: 'RESERVED',
  TenvioItemStatus.packaged: 'PACKAGED',
  TenvioItemStatus.dispatched: 'DISPATCHED',
  TenvioItemStatus.delivered: 'DELIVERED',
  TenvioItemStatus.returned: 'RETURNED',
};

const _$LabelFormatEnumMap = {LabelFormat.standard: 'STANDARD'};

const _$TenvioOrderPhotoStatusEnumMap = {
  TenvioOrderPhotoStatus.processing: 'PROCESSING',
  TenvioOrderPhotoStatus.finished: 'FINISHED',
  TenvioOrderPhotoStatus.other: 'OTHER',
};
