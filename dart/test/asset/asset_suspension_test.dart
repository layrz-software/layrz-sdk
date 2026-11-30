import 'package:flutter_test/flutter_test.dart';
import 'package:layrz_sdk/layrz_sdk.dart';

void main() {
  group('Asset suspension', () {
    test('Asset.fromJson() reads the suspension fields as Unix seconds', () {
      final asset = Asset.fromJson(<String, dynamic>{
        'id': '1',
        'name': 'MBR 29101',
        'isSuspended': true,
        'suspendedAt': 1763400000,
        'lastSuspendedAt': 1763400000,
        'lastReactivatedAt': 1762000000.5,
      });

      expect(asset.isSuspended, isTrue);
      expect(
        asset.suspendedAt,
        DateTime.fromMillisecondsSinceEpoch(1763400000 * 1000),
      );
      expect(
        asset.lastSuspendedAt,
        DateTime.fromMillisecondsSinceEpoch(1763400000 * 1000),
      );
      expect(
        asset.lastReactivatedAt,
        DateTime.fromMillisecondsSinceEpoch(1762000000500),
      );
    });

    test(
      'Asset.fromJson() leaves the suspension dates empty when the API sends null',
      () {
        final asset = Asset.fromJson(<String, dynamic>{
          'id': '1',
          'name': 'MBR 29101',
          'isSuspended': false,
          'suspendedAt': null,
          'lastSuspendedAt': null,
          'lastReactivatedAt': 1762000000,
        });

        expect(asset.isSuspended, isFalse);
        expect(asset.suspendedAt, isNull);
        expect(asset.lastSuspendedAt, isNull);
        expect(asset.lastReactivatedAt, isNotNull);
      },
    );

    test('Asset.fromJson() without suspension fields keeps them null', () {
      final asset = Asset.fromJson(<String, dynamic>{
        'id': '1',
        'name': 'MBR 29101',
      });

      expect(asset.isSuspended, isNull);
      expect(asset.suspendedAt, isNull);
      expect(asset.lastSuspendedAt, isNull);
      expect(asset.lastReactivatedAt, isNull);
    });

    test('Asset JSON round-trip keeps the suspension dates', () {
      final original = Asset.fromJson(<String, dynamic>{
        'id': '1',
        'name': 'MBR 29101',
        'isSuspended': true,
        'lastSuspendedAt': 1763400000,
        'lastReactivatedAt': 1762000000,
      });

      final restored = Asset.fromJson(original.toJson());

      expect(restored.isSuspended, isTrue);
      expect(restored.lastSuspendedAt, original.lastSuspendedAt);
      expect(restored.lastReactivatedAt, original.lastReactivatedAt);
    });

    test('Asset.editSuspension() refuses an id without its flag', () {
      expect(
        () => Asset.editSuspension(
          apiToken: 'token',
          uri: Uri.parse('https://example.com/graphql'),
          assetId: '1',
        ),
        throwsA(isA<AssertionError>()),
      );
      expect(
        () => Asset.editSuspension(
          apiToken: 'token',
          uri: Uri.parse('https://example.com/graphql'),
          suspendDevice: true,
        ),
        throwsA(isA<AssertionError>()),
      );
    });

    test(
      'Asset.editSuspension() refuses a request with neither an asset nor a device',
      () {
        expect(
          () => Asset.editSuspension(
            apiToken: 'token',
            uri: Uri.parse('https://example.com/graphql'),
          ),
          throwsA(isA<AssertionError>()),
        );
      },
    );
  });
}
