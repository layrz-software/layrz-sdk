import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:layrz_sdk/layrz_sdk.dart';

Map<String, dynamic> _roundTrip(Map<String, dynamic> json) => jsonDecode(jsonEncode(json)) as Map<String, dynamic>;

void main() {
  group('TenvioCustomProperty', () {
    test('decodes the MULTIPLE_CHOICES data type', () {
      final property = TenvioCustomProperty.fromJson({
        'name': 'Colors',
        'dataType': 'MULTIPLE_CHOICES',
        'isRequired': true,
        'choices': ['red', 'blue'],
      });

      expect(property.dataType, TenvioPropertyDataType.multipleChoices);
      expect(property.isRequired, true);
      expect(property.choices, ['red', 'blue']);
      expect(_roundTrip(property.toJson())['dataType'], 'MULTIPLE_CHOICES');
    });

    test('defaultValue accepts strings, numbers and JSON structures', () {
      for (final value in <Object>[
        'abc',
        12,
        1.5,
        true,
        ['a', 'b'],
      ]) {
        final property = TenvioCustomProperty.fromJson({'name': 'p', 'dataType': 'STRING', 'defaultValue': value});
        expect(property.defaultValue, value);
      }

      final json = TenvioCustomProperty.fromJson({
        'name': 'p',
        'dataType': 'STRING',
        'defaultValue': <dynamic, dynamic>{
          'nested': <dynamic, dynamic>{'a': 1},
        },
      });
      expect(json.defaultValue, {
        'nested': {'a': 1},
      });
      expect(json.defaultValue, isA<Map<String, dynamic>>());
    });

    test('defaultValue is optional and a missing choices list is empty', () {
      final property = TenvioCustomProperty.fromJson({'name': 'p', 'dataType': 'NUMBER', 'choices': null});
      expect(property.defaultValue, isNull);
      expect(property.choices, isEmpty);
    });

    test('unknown data type falls back to string', () {
      expect(TenvioCustomProperty.fromJson({'name': 'p', 'dataType': 'NOPE'}).dataType, TenvioPropertyDataType.string);
    });

    test('input serializes the wire data type', () {
      final input = TenvioCustomPropertyInput(
        name: 'Tags',
        dataType: TenvioPropertyDataType.multipleChoices,
        choices: ['a'],
        defaultValue: 4,
      );
      final json = _roundTrip(input.toJson());
      expect(json['dataType'], 'MULTIPLE_CHOICES');
      expect(json['defaultValue'], 4);
      expect(TenvioCustomPropertyInput.fromJson(json).dataType, TenvioPropertyDataType.multipleChoices);
    });
  });

  group('TenvioMatrixItem', () {
    final json = {
      'id': '10',
      'name': 'Box',
      'code': null,
      'qrCode': 'tenvio://matrix/10',
      'weight': 1.5,
      'customProperties': [
        {
          'name': 'size',
          'dataType': 'CHOICE',
          'choices': ['S', 'M'],
        },
      ],
      'createdAt': 1700000000,
      'totalOrdered': 7,
      'orders': [
        {'quantity': 3, 'loadedQuantity': 1, 'matrixId': '10', 'orderId': '5'},
      ],
      'items': [
        {'id': '1', 'status': 'AVAILABLE', 'location': 'IN_WAREHOUSE'},
      ],
    };

    test('decodes a null code, orders and totalOrdered', () {
      final matrix = TenvioMatrixItem.fromJson(json);

      expect(matrix.code, isNull);
      expect(matrix.totalOrdered, 7);
      expect(matrix.orders!.single.orderId, '5');
      expect(matrix.orders!.single.loadedQuantity, 1);
      expect(matrix.customProperties!.single.dataType, TenvioPropertyDataType.choice);
      expect(matrix.items!.single.status, TenvioItemStatus.available);
      expect(matrix.createdAt, DateTime.fromMillisecondsSinceEpoch(1700000000 * 1000));
      expect(matrix.label, '00000A');
    });

    test('round trips through toJson', () {
      final matrix = TenvioMatrixItem.fromJson(json);
      expect(TenvioMatrixItem.fromJson(_roundTrip(matrix.toJson())), matrix);
    });

    test('input defaults and nested custom properties', () {
      final input = TenvioMatrixItemInput(
        name: 'Box',
        customProperties: [TenvioCustomPropertyInput(name: 'p')],
      );
      final out = _roundTrip(input.toJson());

      expect(out['id'], isNull);
      expect(out['code'], '');
      expect((out['customProperties'] as List).single['name'], 'p');
    });
  });

  group('TenvioItem', () {
    test('decodes the new fields', () {
      final item = TenvioItem.fromJson({
        'id': '1',
        'matrixId': '10',
        'location': 'IN_PACKAGE',
        'status': 'PACKAGED',
        'packageId': '3',
        'orderId': '5',
        'customProperties': <dynamic, dynamic>{'a': 1},
        'order': {'id': '5', 'ownerId': '1', 'status': 'PROCESSING'},
        'package': {'id': '3', 'trackingId': 'T', 'status': 'PACKAGING', 'createdAt': 1, 'updatedAt': 2},
      });

      expect(item.location, TenvioItemLocation.inPackage);
      expect(item.status, TenvioItemStatus.packaged);
      expect(item.packageId, '3');
      expect(item.orderId, '5');
      expect(item.order!.status, TenvioOrderStatus.processing);
      expect(item.package!.status, TenvioPackageStatus.packaging);
      expect(item.customProperties, {'a': 1});
    });

    test('unknown location and status are tolerated', () {
      final item = TenvioItem.fromJson({'id': '1', 'location': 'NOPE', 'status': 'NOPE'});
      expect(item.location, TenvioItemLocation.unknown);
      expect(item.status, isNull);
    });

    test('has no movements field', () {
      expect(TenvioItem.fromJson({'id': '1'}).toJson().containsKey('movements'), false);
    });

    test('input never sends the unknown location', () {
      expect(_roundTrip(TenvioItemInput(matrixId: '1').toJson())['location'], 'IN_WAREHOUSE');
      expect(
        TenvioItemInput(matrixId: '1', location: TenvioItemLocation.unknown).toJson().containsKey('location'),
        false,
      );
      expect(TenvioItemInput.fromJson({'location': 'NOPE'}).location, TenvioItemLocation.unknown);
    });

    test('bulk input serializes the flat arguments', () {
      final input = TenvioBulkInput(matrixId: '1', warehouseId: '2', quantity: 3, customProperties: {'a': 1});
      expect(_roundTrip(input.toJson()), {
        'customProperties': {'a': 1},
        'matrixId': '1',
        'quantity': 3,
        'warehouseId': '2',
      });
    });
  });

  group('TenvioOrder', () {
    final json = {
      'id': '5',
      'ownerId': '1',
      'warehouseId': null,
      'status': 'PENDING',
      'destinationType': 'UNREGISTERED_USER',
      'destinationUnregistered': {'name': 'Ana', 'addressIsPlusCode': true},
      'notes': ['n1'],
      'requiresPhotos': true,
      'itemsIds': ['1', '2'],
      'itemQuantities': [
        {'quantity': 2, 'matrixId': '10', 'orderId': '5'},
      ],
      'statusPhotos': [
        {
          'status': 'PROCESSING',
          'urls': ['a.png', 'b.png'],
          'packageId': '3',
        },
      ],
    };

    test('decodes a null warehouse, itemsIds and the order photos', () {
      final order = TenvioOrder.fromJson(json);

      expect(order.warehouse, isNull);
      expect(order.warehouseId, isNull);
      expect(order.status, TenvioOrderStatus.pending);
      expect(order.destinationType, TenvioDestinationType.unregisteredUser);
      expect(order.destinationUnregistered!.name, 'Ana');
      expect(order.destinationUnregistered!.addressIsPlusCode, true);
      expect(order.destinationUnregistered!.email, isNull);
      expect(order.itemsIds, ['1', '2']);
      expect(order.itemQuantities!.single.quantity, 2);
      expect(order.statusPhotos!.single.urls, ['a.png', 'b.png']);
      expect(order.statusPhotos!.single.packageId, '3');
      expect(order.statusPhotos!.single.photoStatus, TenvioOrderPhotoStatus.processing);
      expect(order.orderId, '000005');
    });

    test('has no packedImage field and round trips', () {
      final order = TenvioOrder.fromJson(json);
      final out = _roundTrip(order.toJson());

      expect(out.containsKey('packedImage'), false);
      expect(TenvioOrder.fromJson(out), order);
    });

    test('unknown status decodes to unknown, unknown destination type to null', () {
      final order = TenvioOrder.fromJson({'id': '1', 'ownerId': '1', 'status': 'NOPE', 'destinationType': 'NOPE'});
      expect(order.status, TenvioOrderStatus.unknown);
      expect(order.destinationType, isNull);
    });

    test('input omits the unknown status and keeps the wire names', () {
      final input = TenvioOrderInput(id: '5', warehouseId: '1', status: TenvioOrderStatus.pending)
        ..itemQuantities = [TenvioItemQuantityInput(quantity: 2, matrixId: '10')]
        ..destinationType = TenvioDestinationType.user
        ..destinationUnregistered = TenvioUnregisteredUserInput(name: 'Ana', addressIsPlusCode: true);
      final out = _roundTrip(input.toJson());

      expect(out['status'], 'PENDING');
      expect(out['destinationType'], 'TENVIO_USER');
      expect(out['itemQuantities'], [
        {'quantity': 2, 'matrixId': '10'},
      ]);
      expect(out['destinationUnregistered']['addressIsPlusCode'], true);
      expect(out.containsKey('items'), false);

      input.status = TenvioOrderStatus.unknown;
      expect(input.toJson().containsKey('status'), false);
      expect(TenvioOrderInput(status: TenvioOrderStatus.draft).orderId, 'N/A');
    });
  });

  group('TenvioPackage', () {
    final json = {
      'id': '3',
      'trackingId': 'TRK',
      'orderId': '5',
      'status': 'DROP_OFF_FAILED',
      'dropOffFailedReason': 'Nobody home',
      'driverId': '9',
      'driver': {'id': '9', 'name': 'Drv'},
      'packersIds': ['1'],
      'packers': [
        {'id': '1', 'name': 'P'},
      ],
      'totalItems': 4,
      'appId': '7',
      'createdAt': 1,
      'updatedAt': 2,
      'items': [
        {'matrixId': '10', 'quantity': 4},
      ],
      'destinationType': 'TENVIO_WAREHOUSE',
      'history': [
        {
          'status': 'IN_TRANSIT',
          'updatedAt': 3,
          'madeById': '9',
          'images': ['i.png'],
        },
      ],
    };

    test('decodes the new fields', () {
      final package = TenvioPackage.fromJson(json);

      expect(package.status, TenvioPackageStatus.dropoffFailed);
      expect(package.dropOffFailedReason, 'Nobody home');
      expect(package.driver!.name, 'Drv');
      expect(package.driverId, '9');
      expect(package.packersIds, ['1']);
      expect(package.packers!.single.id, '1');
      expect(package.totalItems, 4);
      expect(package.appId, '7');
      expect(package.orderId, '5');
      expect(package.destinationType, TenvioDestinationType.warehouse);
      expect(package.items!.single.quantity, 4);
      expect(package.history!.single.status, TenvioPackageStatus.transit);
      expect(package.history!.single.madeById, '9');
      expect(package.isCurrent, false);
      expect(package.requiresPhotos, false);
    });

    test('round trips through toJson', () {
      final package = TenvioPackage.fromJson(json);
      expect(TenvioPackage.fromJson(_roundTrip(package.toJson())), package);
    });

    test('tracked package decodes its id and history', () {
      final tracked = TrackedTenvioPackage.fromJson({
        'id': '3',
        'trackingId': 'TRK',
        'status': 'ARRIVING_SOON',
        'driverName': 'Drv',
        'latitude': 1.5,
        'longitude': 2.5,
        'destinationLatitude': 3.5,
        'destinationLongitude': 4.5,
        'updatedAt': 10,
        'history': [
          {'status': 'DELIVERED', 'updatedAt': 9},
        ],
      });

      expect(tracked.id, '3');
      expect(tracked.status, TenvioPackageStatus.arrivingSoon);
      expect(tracked.history.single.status, TenvioPackageStatus.delivered);
      expect(TrackedTenvioPackage.fromJson(_roundTrip(tracked.toJson())), tracked);
    });

    test('tracked package without history has an empty history', () {
      final tracked = TrackedTenvioPackage.fromJson({'trackingId': 'T', 'status': 'PENDING', 'updatedAt': 1});
      expect(tracked.id, isNull);
      expect(tracked.history, isEmpty);
    });
  });

  group('TenvioDispatchGuide', () {
    final json = {
      'id': '12',
      'ownerId': '1',
      'status': 'WAITING_LOAD',
      'qrCode': 'qr',
      'driverId': '9',
      'driver': {'id': '9', 'name': 'Drv'},
      'packagesIds': ['3'],
      'packages': [
        {'id': '3', 'trackingId': 'TRK', 'status': 'LOADING', 'createdAt': 1, 'updatedAt': 2},
      ],
      'hasRoute': true,
      'route': ['3'],
      'createdAt': 1,
      'updatedAt': 2,
    };

    test('decodes the guide, its owner and packages', () {
      final guide = TenvioDispatchGuide.fromJson(json);

      expect(guide.ownerId, '1');
      expect(guide.status, TenvioDispatchGuideStatus.waitingLoad);
      expect(guide.driver!.id, '9');
      expect(guide.packages.single.status, TenvioPackageStatus.loading);
      expect(guide.route, ['3']);
      expect(guide.label, '00000C');
      expect(TenvioDispatchGuide.fromJson(_roundTrip(guide.toJson())), guide);
    });

    test('input has no warehouseId nor status', () {
      final input = TenvioDispatchGuideInput(id: '12', driverId: '9', packagesIds: ['3'], hasRoute: true, route: ['3']);
      final out = _roundTrip(input.toJson());

      expect(out.keys.toSet(), {'id', 'driverId', 'loaderId', 'hasRoute', 'route', 'packagesIds'});
      expect(input.label, '00000C');
      expect(TenvioDispatchGuideInput().label, isNull);
    });
  });

  group('Other models', () {
    test('TenvioDriver allows a null name and decodes the telemetry fields', () {
      final driver = TenvioDriver.fromJson({'id': '9', 'name': null, 'username': 'drv', 'maskedDeviceId': '55'});
      expect(driver.name, isNull);
      expect(driver.username, 'drv');
      expect(driver.maskedDeviceId, '55');
      expect(TenvioDriver.fromJson(_roundTrip(driver.toJson())), driver);
    });

    test('TenvioDriverInput keeps its fields', () {
      expect(_roundTrip(TenvioDriverInput(name: 'A', email: 'a@b.c', username: 'u').toJson()), {
        'id': null,
        'name': 'A',
        'email': 'a@b.c',
        'username': 'u',
      });
    });

    test('TenvioUnregisteredUser allows null name and email and decodes its orders', () {
      final user = TenvioUnregisteredUser.fromJson({
        'name': null,
        'email': null,
        'addressIsPlusCode': false,
        'orders': [
          {'id': '5', 'ownerId': '1', 'status': 'DRAFT'},
        ],
      });
      expect(user.name, isNull);
      expect(user.email, isNull);
      expect(user.addressIsPlusCode, false);
      expect(user.orders!.single.id, '5');
    });

    test('TenvioUnregisteredUserInput sends addressIsPlusCode', () {
      expect(_roundTrip(TenvioUnregisteredUserInput(name: 'A').toJson())['addressIsPlusCode'], false);
    });

    test('TenvioMonitorAccess and its input round trip', () {
      final access = TenvioMonitorAccess.fromJson({'reception': true, 'warehouse': false, 'dispatch': true});
      expect(access.reception, true);
      expect(access.dispatch, true);
      expect(_roundTrip(TenvioMonitorAccessInput(reception: true).toJson()), {
        'reception': true,
        'warehouse': false,
        'dispatch': false,
      });
    });

    test('TenvioRoute and the home items decode', () {
      final route = TenvioRoute.fromJson({
        'eta': 120.5,
        'route': ['1', '2'],
      });
      expect(route.eta, 120.5);
      expect(route.route, ['1', '2']);

      final home = TenvioHomeDriverItem.fromJson({
        'warehouseId': '2',
        'warehouse': {'id': '2', 'name': 'W'},
        'dispatchGuides': [
          {
            'containsHighPriority': true,
            'packagesCount': 3,
            'destinationsCount': 2,
            'updatedAt': 10,
            'dispatchGuideId': '12',
          },
        ],
      });
      expect(home.warehouse!.name, 'W');
      expect(home.dispatchGuides.single.containsHighPriority, true);
      expect(home.dispatchGuides.single.packagesCount, 3);
      expect(home.dispatchGuides.single.dispatchGuideId, '12');
      expect(TenvioHomeDriverItem.fromJson({}).dispatchGuides, isEmpty);
    });

    test('TenvioDestinationSetup serializes as the setup input', () {
      final setup = TenvioDestinationSetup(address: '8F', latitude: 1.0, longitude: 2.0, addressIsPlusCode: true);
      expect(_roundTrip(setup.toJson()), {
        'address': '8F',
        'latitude': 1.0,
        'longitude': 2.0,
        'addressIsPlusCode': true,
      });
    });
  });
}
