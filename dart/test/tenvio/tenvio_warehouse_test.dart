import 'package:flutter_test/flutter_test.dart';
import 'package:layrz_sdk/layrz_sdk.dart';

const _nameless = <String, dynamic>{'id': '35101', 'name': null, 'mode': null};
const _named = <String, dynamic>{'id': '2', 'name': 'W', 'mode': null};

/// Decodes every model that holds a warehouse as an [Asset], with [warehouse] in every warehouse field, and returns
/// the decoded warehouses with their sibling identifiers.
Map<String, (Asset?, String?)> _decode(Map<String, dynamic> warehouse) {
  final json = <String, dynamic>{
    'id': '1',
    'warehouseId': '35101',
    'warehouse': warehouse,
    'destinationWarehouseId': '35102',
    'destinationWarehouse': warehouse,
    'ownerId': '3',
    'trackingId': 'T-1',
    'status': 'PENDING',
    'createdAt': 1700000000,
    'updatedAt': 1700000000,
  };

  final item = TenvioItem.fromJson(json);
  final order = TenvioOrder.fromJson(json);
  final package = TenvioPackage.fromJson(json);
  final guide = TenvioDispatchGuide.fromJson(json);
  final home = TenvioHomeDriverItem.fromJson(json);

  return {
    'TenvioItem.warehouse': (item.warehouse, item.warehouseId),
    'TenvioOrder.warehouse': (order.warehouse, order.warehouseId),
    'TenvioOrder.destinationWarehouse': (order.destinationWarehouse, order.destinationWarehouseId),
    'TenvioPackage.warehouse': (package.warehouse, package.warehouseId),
    'TenvioPackage.destinationWarehouse': (package.destinationWarehouse, package.destinationWarehouseId),
    'TenvioDispatchGuide.warehouse': (guide.warehouse, guide.warehouseId),
    'TenvioHomeDriverItem.warehouse': (home.warehouse, home.warehouseId),
  };
}

void main() {
  group('Tenvio nested warehouse', () {
    test('a warehouse with a null name decodes as null and keeps the identifier', () {
      for (final MapEntry(:key, :value) in _decode(_nameless).entries) {
        final (warehouse, id) = value;
        expect(warehouse, isNull, reason: key);
        expect(id, key.endsWith('destinationWarehouse') ? '35102' : '35101', reason: key);
      }
    });

    test('a named warehouse still decodes', () {
      for (final MapEntry(:key, :value) in _decode(_named).entries) {
        final (warehouse, _) = value;
        expect(warehouse?.id, '2', reason: key);
        expect(warehouse?.name, 'W', reason: key);
      }
    });
  });
}
