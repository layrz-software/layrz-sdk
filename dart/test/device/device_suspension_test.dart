import 'package:flutter_test/flutter_test.dart';
import 'package:layrz_sdk/layrz_sdk.dart';

void main() {
  group('Device suspension', () {
    test('Device.fromJson() reads the suspension fields as Unix seconds', () {
      final device = Device.fromJson(<String, dynamic>{
        'id': '11139',
        'name': 'MBR 29101',
        'ident': '860665055835929',
        'isSuspended': true,
        'suspendedAt': 1763400000,
        'lastSuspendedAt': 1763400000,
        'lastReactivatedAt': 1762000000,
      });

      expect(device.isSuspended, isTrue);
      expect(
        device.suspendedAt,
        DateTime.fromMillisecondsSinceEpoch(1763400000 * 1000),
      );
      expect(
        device.lastSuspendedAt,
        DateTime.fromMillisecondsSinceEpoch(1763400000 * 1000),
      );
      expect(
        device.lastReactivatedAt,
        DateTime.fromMillisecondsSinceEpoch(1762000000 * 1000),
      );
    });

    test(
      'Device.fromJson() leaves the suspension dates empty when the API sends null',
      () {
        final device = Device.fromJson(<String, dynamic>{
          'id': '11139',
          'name': 'MBR 29101',
          'ident': '860665055835929',
          'isSuspended': false,
          'suspendedAt': null,
          'lastSuspendedAt': 1763400000,
          'lastReactivatedAt': null,
        });

        expect(device.isSuspended, isFalse);
        expect(device.suspendedAt, isNull);
        expect(device.lastSuspendedAt, isNotNull);
        expect(device.lastReactivatedAt, isNull);
      },
    );

    test('Device JSON round-trip keeps the suspension dates', () {
      final original = Device.fromJson(<String, dynamic>{
        'id': '11139',
        'name': 'MBR 29101',
        'ident': '860665055835929',
        'isSuspended': true,
        'lastSuspendedAt': 1763400000,
        'lastReactivatedAt': 1762000000,
      });

      final restored = Device.fromJson(original.toJson());

      expect(restored.isSuspended, isTrue);
      expect(restored.lastSuspendedAt, original.lastSuspendedAt);
      expect(restored.lastReactivatedAt, original.lastReactivatedAt);
    });
  });
}
