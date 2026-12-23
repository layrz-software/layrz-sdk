import 'dart:convert';
import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:layrz_sdk/layrz_sdk.dart';

/// One request received by the fake API.
class _Request {
  _Request(this.query, this.variables, this.headers);

  final String query;
  final Map<String, dynamic> variables;
  final HttpHeaders headers;
}

void main() {
  LayrzApiExtras.name = 'layrz-sdk-dart-tests';
  LayrzApiExtras.version = '1.0.0';

  late HttpServer server;
  late Map<String, dynamic> response;
  late _Request request;
  var calls = 0;

  setUp(() async {
    calls = 0;
    HttpOverrides.global = null;
    server = await HttpServer.bind(InternetAddress.loopbackIPv4, 0);
    server.listen((incoming) async {
      calls++;
      final body = jsonDecode(await utf8.decoder.bind(incoming).join()) as Map<String, dynamic>;
      request = _Request(body['query'] as String, (body['variables'] as Map).cast<String, dynamic>(), incoming.headers);
      incoming.response
        ..headers.contentType = ContentType.json
        ..write(jsonEncode({'data': response}));
      await incoming.response.close();
    });
  });

  tearDown(() => server.close(force: true));

  Uri uri() => Uri.parse('http://127.0.0.1:${server.port}/graphql');

  Map<String, dynamic> ok(String operation, [Object? result]) => {
    operation: {'status': 'OK', 'errors': null, 'result': ?result},
  };

  void expectAuth() {
    expect(request.headers.value('Authorization'), 'LayrzToken tok');
    expect(request.variables.containsKey('apiToken'), false);
    expect(request.query, isNot(contains(r'$apiToken')));
    expect(request.query, isNot(contains('apiToken:')));
    expect(request.variables['appId'], 'app1');
  }

  group('result-less mutations do not select result', () {
    test('deleteMultiple of drivers, items and matrix items', () async {
      final cases = <String, Future<bool> Function()>{
        'deleteTenvioDrivers': () =>
            TenvioDriver.deleteMultiple(ids: ['1', '2'], apiToken: 'tok', uri: uri(), appId: 'app1'),
        'deleteTenvioItems': () =>
            TenvioItem.deleteMultiple(ids: ['1', '2'], apiToken: 'tok', uri: uri(), appId: 'app1'),
        'deleteTenvioMatrixItems': () =>
            TenvioMatrixItem.deleteMultiple(ids: ['1', '2'], apiToken: 'tok', uri: uri(), appId: 'app1'),
      };

      for (final entry in cases.entries) {
        response = ok(entry.key);
        expect(await entry.value(), true, reason: entry.key);
        expect(request.query, contains('${entry.key}(ids: \$ids, appId: \$appId)'));
        expect(request.query, contains(r'$ids: [ID]!'));
        expect(request.query, isNot(contains('result')), reason: entry.key);
        expect(request.variables['ids'], ['1', '2']);
        expectAuth();
      }
    });

    test('closeCurrent and loadItems', () async {
      response = ok('closeCurrentTenvioPackage');
      final closed = await TenvioPackage.closeCurrent(
        orderId: '5',
        packageId: '3',
        apiToken: 'tok',
        uri: uri(),
        appId: 'app1',
      );
      expect(closed.$1, ApiStatus.ok);
      expect(closed.$3, true);
      expect(request.query, isNot(contains('result')));
      expect(request.variables, {'appId': 'app1', 'orderId': '5', 'packageId': '3'});
      expectAuth();

      response = ok('loadTenvioItemsIntoAPackage');
      final loaded = await TenvioPackage.loadItems(
        orderId: '5',
        packageId: '3',
        matrixId: '10',
        quantity: 2,
        apiToken: 'tok',
        uri: uri(),
        appId: 'app1',
      );
      expect(loaded.$3, true);
      expect(request.query, isNot(contains('result')));
      expect(request.variables['quantity'], 2);
      expect(request.variables['photos'], isEmpty);
      expectAuth();
    });

    test('a failed status is reported and nothing is returned', () async {
      response = {
        'deleteTenvioItems': {'status': 'ACCESS_DENIED', 'errors': null},
      };
      ApiStatus? reported;

      final deleted = await TenvioItem.deleteMultiple(
        ids: ['1'],
        apiToken: 'tok',
        uri: uri(),
        appId: 'app1',
        onResponse: (status) => reported = status,
      );

      expect(deleted, false);
      expect(reported, ApiStatus.accessDenied);
    });
  });

  group('queries', () {
    test('matrix items fetchAll, fetch and pagination', () async {
      response = ok('tenvioMatrixItems', [
        {'id': '1', 'name': 'Box'},
        {'id': '2', 'name': 'Bag'},
      ]);

      final all = await TenvioMatrixItem.fetchAll(apiToken: 'tok', uri: uri(), appId: 'app1', limit: 10, offset: 5);
      expect(all.map((e) => e.name), ['Box', 'Bag']);
      expect(request.query, contains('tenvioMatrixItems(appId: \$appId, id: \$id, limit: \$limit, offset: \$offset)'));
      expect(request.variables['limit'], 10);
      expect(request.variables['offset'], 5);
      expect(request.query, contains('...tenvioMatrixItemFragment'));
      expectAuth();

      final one = await TenvioMatrixItem.fetch(id: '1', apiToken: 'tok', uri: uri(), appId: 'app1');
      expect(one!.id, '1');
      expect(request.variables['id'], '1');
    });

    test('fetch answers null for an empty list and on a non-ok status', () async {
      response = ok('tenvioItems', <dynamic>[]);
      expect(await TenvioItem.fetch(id: '1', apiToken: 'tok', uri: uri(), appId: 'app1'), isNull);

      response = {
        'tenvioItems': {'status': 'UNAUTHORIZED', 'errors': null},
      };
      expect(await TenvioItem.fetchAll(apiToken: 'tok', uri: uri(), appId: 'app1'), isEmpty);
    });

    test('drivers, orders, dispatch guides and packages use their operation names', () async {
      response = ok('tenvioDrivers', [
        {'id': '9', 'name': 'Drv'},
      ]);
      expect((await TenvioDriver.fetchAll(apiToken: 'tok', uri: uri(), appId: 'app1')).single.name, 'Drv');
      expect(request.query, contains('tenvioDrivers('));

      response = ok('tenvioOrders', [
        {'id': '5', 'ownerId': '1', 'status': 'DRAFT'},
      ]);
      expect(
        (await TenvioOrder.fetchAll(apiToken: 'tok', uri: uri(), appId: 'app1')).single.status,
        TenvioOrderStatus.draft,
      );
      expect(request.query, contains('tenvioOrders('));

      response = ok('tenvioDispatchGuides', [
        {'id': '12', 'status': 'DRAFT', 'createdAt': 1, 'updatedAt': 2},
      ]);
      final guide = await TenvioDispatchGuide.fetch(id: '12', apiToken: 'tok', uri: uri(), appId: 'app1');
      expect(guide!.status, TenvioDispatchGuideStatus.draft);
      expect(request.query, contains('tenvioDispatchGuides('));

      response = ok('tenvioPackages', [
        {'id': '3', 'trackingId': 'T', 'status': 'PENDING', 'createdAt': 1, 'updatedAt': 2},
      ]);
      final package = await TenvioPackage.fetch(id: '3', apiToken: 'tok', uri: uri(), appId: 'app1');
      expect(package!.trackingId, 'T');
      expect(request.query, contains('signature'));
      expect(request.query, contains('fragment tenvioPackageHistoryDetailedFragment on PackageHistory'));
    });

    test('open selects the light package', () async {
      response = ok('openTenvioPackage', {
        'id': '3',
        'trackingId': 'T',
        'status': 'PACKAGING',
        'createdAt': 1,
        'updatedAt': 2,
      });

      final package = await TenvioPackage.open(orderId: '5', apiToken: 'tok', uri: uri(), appId: 'app1');

      expect(package!.status, TenvioPackageStatus.packaging);
      expect(request.variables['orderId'], '5');
      expect(request.query, contains('openTenvioPackage(appId: \$appId, orderId: \$orderId)'));
      expectAuth();
    });

    test('track works without token nor app id', () async {
      response = ok('trackTenvioPackage', {'trackingId': 'T', 'status': 'IN_TRANSIT', 'updatedAt': 1});

      final tracked = await TenvioPackage.track(trackingId: 'T', uri: uri());

      expect(tracked!.status, TenvioPackageStatus.transit);
      expect(request.headers.value('Authorization'), isNull);
      expect(request.variables, {'trackingId': 'T'});
      expect(request.query, contains(r'$appId: ID'));
      expect(request.query, isNot(contains(r'$appId: ID!')));
      expect(request.query, isNot(contains('apiToken')));
    });

    test('track sends the token and app id when given', () async {
      response = ok('trackTenvioPackage', {'trackingId': 'T', 'status': 'PENDING', 'updatedAt': 1});

      await TenvioPackage.track(trackingId: 'T', uri: uri(), apiToken: 'tok', appId: 'app1');

      expectAuth();
    });

    test('fetchReceiving decodes tracked packages', () async {
      response = ok('receivingTenvioPackages', [
        {'trackingId': 'T', 'status': 'DELIVERED', 'updatedAt': 1},
      ]);

      final packages = await TenvioPackage.fetchReceiving(apiToken: 'tok', uri: uri(), appId: 'app1', trackingId: 'T');

      expect(packages.single.status, TenvioPackageStatus.delivered);
      expect(request.variables['trackingId'], 'T');
      expectAuth();
    });

    test('monitor access can be null', () async {
      response = {
        'tenvioMonitorAccess': {'status': 'OK', 'errors': null, 'result': null},
      };
      expect(await TenvioMonitorAccess.fetch(apiToken: 'tok', uri: uri(), appId: 'app1'), isNull);

      response = ok('tenvioMonitorAccess', {'reception': true, 'warehouse': false, 'dispatch': false});
      final access = await TenvioMonitorAccess.fetch(apiToken: 'tok', uri: uri(), appId: 'app1');
      expect(access!.reception, true);
      expectAuth();
    });
  });

  group('mutations', () {
    test('input save picks add or edit and sends the typed data', () async {
      response = ok('addTenvioMatrixItem', {'id': '1', 'name': 'Box'});
      final created = await TenvioMatrixItemInput(name: 'Box').save(apiToken: 'tok', uri: uri(), appId: 'app1');
      expect(created.$1, ApiStatus.ok);
      expect(created.$3!.name, 'Box');
      expect(request.query, contains(r'$data: TenvioMatrixItemInput!'));
      expect((request.variables['data'] as Map)['name'], 'Box');
      expectAuth();

      response = ok('editTenvioMatrixItem', {'id': '1', 'name': 'Box 2'});
      await TenvioMatrixItemInput(id: '1', name: 'Box 2').save(apiToken: 'tok', uri: uri(), appId: 'app1');
      expect(request.query, contains('editTenvioMatrixItem('));

      response = ok('addTenvioItem', {'id': '1'});
      await TenvioItemInput(matrixId: '2').save(apiToken: 'tok', uri: uri(), appId: 'app1');
      expect(request.query, contains('addTenvioItem('));
      expect(request.query, contains(r'$data: TenvioItemInput!'));

      response = ok('editTenvioDriver', {'id': '9'});
      await TenvioDriverInput(id: '9', name: 'D').save(apiToken: 'tok', uri: uri(), appId: 'app1');
      expect(request.query, contains('editTenvioDriver('));

      response = ok('saveTenvioMonitorAccess', {'reception': true, 'warehouse': true, 'dispatch': true});
      final access = await TenvioMonitorAccessInput(reception: true).save(apiToken: 'tok', uri: uri(), appId: 'app1');
      expect(access.$3!.warehouse, true);
      expect(request.query, contains(r'$data: TenvioMonitorAccessInput!'));
    });

    test('order save sends shouldStart', () async {
      response = ok('editTenvioOrder', {'id': '5', 'ownerId': '1', 'status': 'PENDING'});

      final saved = await TenvioOrderInput(id: '5', warehouseId: '1').save(
        apiToken: 'tok',
        uri: uri(),
        appId: 'app1',
        shouldStart: true,
      );

      expect(saved.$3!.status, TenvioOrderStatus.pending);
      expect(request.variables['shouldStart'], true);
      expect(request.query, contains(r'$shouldStart: Boolean'));
      expect(request.query, contains(r'$data: TenvioOrderInput!'));
      expectAuth();
    });

    test('order workflow actions', () async {
      final order = {'id': '5', 'ownerId': '1', 'status': 'PROCESSING'};
      final calls = <String, Future<StandardResponse<TenvioOrder>> Function()>{
        'initializeTenvioOrder': () =>
            TenvioOrder.initialize(warehouseId: '2', apiToken: 'tok', uri: uri(), appId: 'app1'),
        'startPackingTenvioOrder': () =>
            TenvioOrder.startPacking(orderId: '5', apiToken: 'tok', uri: uri(), appId: 'app1'),
        'closeTenvioOrder': () => TenvioOrder.close(orderId: '5', apiToken: 'tok', uri: uri(), appId: 'app1'),
      };

      for (final entry in calls.entries) {
        response = ok(entry.key, order);
        final result = await entry.value();
        expect(result.$3!.id, '5', reason: entry.key);
        expect(request.query, contains('${entry.key}('));
        expectAuth();
      }
    });

    test('package initialize sends the optional tracking id', () async {
      response = ok('initializeTenvioPackage', {
        'id': '3',
        'trackingId': 'MINE',
        'status': 'PACKAGING',
        'createdAt': 1,
        'updatedAt': 2,
      });

      final created = await TenvioPackage.initialize(
        orderId: '5',
        trackingId: 'MINE',
        apiToken: 'tok',
        uri: uri(),
        appId: 'app1',
      );

      expect(created.$3!.trackingId, 'MINE');
      expect(request.variables['trackingId'], 'MINE');
      expectAuth();
    });

    test('dispatch guide actions', () async {
      final guide = {'id': '12', 'status': 'LOADING', 'createdAt': 1, 'updatedAt': 2};
      final calls = <String, Future<StandardResponse<TenvioDispatchGuide>> Function()>{
        'initializeTenvioDispatchGuide': () =>
            TenvioDispatchGuide.initialize(warehouseId: '2', apiToken: 'tok', uri: uri(), appId: 'app1'),
        'startLoadingTenvioDispatchGuide': () =>
            TenvioDispatchGuide.startLoading(guideId: '12', apiToken: 'tok', uri: uri(), appId: 'app1'),
        'loadTenvioPackage': () =>
            TenvioDispatchGuide.load(guideId: '12', packageId: '3', apiToken: 'tok', uri: uri(), appId: 'app1'),
        'startValidationOfTenvioDispatchGuide': () =>
            TenvioDispatchGuide.startValidation(guideId: '12', apiToken: 'tok', uri: uri(), appId: 'app1'),
      };

      for (final entry in calls.entries) {
        response = ok(entry.key, guide);
        final result = await entry.value();
        expect(result.$3!.status, TenvioDispatchGuideStatus.loading, reason: entry.key);
        expect(request.query, contains('${entry.key}('));
        expectAuth();
        if (entry.key == 'loadTenvioPackage') expect(request.variables['photos'], isEmpty);
      }
    });

    test('dispatch guide save sends shouldStart and requires an id', () async {
      response = ok('editTenvioDispatchGuide', {'id': '12', 'status': 'PENDING', 'createdAt': 1, 'updatedAt': 2});

      final saved = await TenvioDispatchGuideInput(id: '12', driverId: '9').save(
        apiToken: 'tok',
        uri: uri(),
        appId: 'app1',
        shouldStart: true,
      );

      expect(saved.$3!.status, TenvioDispatchGuideStatus.pending);
      expect(request.variables['shouldStart'], true);
      expect((request.variables['data'] as Map).keys, isNot(contains('warehouseId')));
      expect((request.variables['data'] as Map).keys, isNot(contains('status')));
      expectAuth();

      final before = calls;
      ApiStatus? reported;
      final missing = await TenvioDispatchGuideInput().save(
        apiToken: 'tok',
        uri: uri(),
        appId: 'app1',
        onResponse: (status) => reported = status,
      );
      expect(missing, (ApiStatus.badRequest, null, null));
      expect(reported, ApiStatus.badRequest);
      expect(calls, before);
    });

    test('labels return the base64 string and send the format', () async {
      final calls = <String, Future<String?> Function()>{
        'generateTenvioItemLabel': () =>
            TenvioItem.generateLabel(itemId: '1', apiToken: 'tok', uri: uri(), appId: 'app1'),
        'generateTenvioPackageLabel': () =>
            TenvioPackage.generateLabel(packageId: '3', apiToken: 'tok', uri: uri(), appId: 'app1'),
        'generateTenvioDispatchGuideLabel': () =>
            TenvioDispatchGuide.generateLabel(dispatchGuideId: '12', apiToken: 'tok', uri: uri(), appId: 'app1'),
      };

      for (final entry in calls.entries) {
        response = ok(entry.key, 'iVBORw0KGgo=');
        expect(await entry.value(), 'iVBORw0KGgo=', reason: entry.key);
        expect(request.variables['format'], 'STANDARD');
        expect(request.query, contains(r'$format: LabelFormat!'));
        expectAuth();
      }
      expect(request.variables.keys, contains('dispatchGuideId'));
    });

    test('bulk add sends flat arguments and decodes the created items', () async {
      response = ok('bulkAddTenvioItem', [
        {
          'id': '1',
          'customProperties': {'a': 1},
        },
        {
          'id': '2',
          'customProperties': {'a': 1},
        },
      ]);

      final created = await TenvioItem.bulkAdd(
        matrixId: '10',
        warehouseId: '2',
        quantity: 2,
        customProperties: {'a': 1},
        apiToken: 'tok',
        uri: uri(),
        appId: 'app1',
      );

      expect(created.$3!.map((e) => e.id), ['1', '2']);
      expect(request.variables, {
        'matrixId': '10',
        'appId': 'app1',
        'warehouseId': '2',
        'quantity': 2,
        'customProperties': {'a': 1},
      });
      expect(request.query, contains(r'$customProperties: Json'));
      expect(request.query, isNot(contains('data')));
      expectAuth();
    });

    test('bulk input without a required value does not call the API', () async {
      final before = calls;

      final result = await TenvioBulkInput(matrixId: '1').save(apiToken: 'tok', uri: uri(), appId: 'app1');

      expect(result.$1, ApiStatus.badRequest);
      expect(calls, before);
    });

    test('destination setup returns the user without selecting tenvioPhone', () async {
      response = ok('tenvioDestinationSetup', {
        'id': '1',
        'name': 'Ana',
        'tenvioAddress': '8F',
        'tenvioLatitude': 1.0,
        'tenvioLongitude': 2.0,
        'tenvioAddressIsPlusCode': true,
      });

      final saved = await TenvioDestinationSetup(address: '8F', addressIsPlusCode: true).save(
        apiToken: 'tok',
        uri: uri(),
        appId: 'app1',
      );

      expect(saved.$3!.tenvioAddress, '8F');
      expect(saved.$3!.tenvioAddressIsPlusCode, true);
      expect(request.query, isNot(contains('tenvioPhone')));
      expect(request.query, contains(r'$data: TenvioDestinationSetupInput!'));
      expectAuth();
    });

    test('an unreachable API answers an internal error', () async {
      final port = server.port;
      await server.close(force: true);

      final result = await TenvioOrder.close(
        orderId: '5',
        apiToken: 'tok',
        uri: Uri.parse('http://127.0.0.1:$port/graphql'),
        appId: 'app1',
      );

      expect(result, (ApiStatus.internalError, null, null));
      server = await HttpServer.bind(InternetAddress.loopbackIPv4, 0);
    });
  });
}
