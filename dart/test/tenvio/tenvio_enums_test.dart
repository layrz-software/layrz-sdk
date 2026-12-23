import 'package:flutter/widgets.dart' show Color;
import 'package:flutter_test/flutter_test.dart';
import 'package:layrz_sdk/layrz_sdk.dart';

void main() {
  group('Tenvio status enums', () {
    test('TenvioOrderStatus round trips every wire value', () {
      const wire = {
        TenvioOrderStatus.draft: 'DRAFT',
        TenvioOrderStatus.pending: 'PENDING',
        TenvioOrderStatus.processing: 'PROCESSING',
        TenvioOrderStatus.finished: 'FINISHED',
      };
      wire.forEach((value, json) {
        expect(value.toJson(), json);
        expect(value.toString(), json);
        expect(TenvioOrderStatus.fromJson(json), value);
      });
      expect(TenvioOrderStatus.fromJson('NOPE'), TenvioOrderStatus.unknown);
    });

    test('TenvioPackageStatus keeps the IN_TRANSIT and DROP_OFF_FAILED wire values', () {
      expect(TenvioPackageStatus.transit.toJson(), 'IN_TRANSIT');
      expect(TenvioPackageStatus.dropoffFailed.toJson(), 'DROP_OFF_FAILED');
      expect(TenvioPackageStatus.fromJson('IN_TRANSIT'), TenvioPackageStatus.transit);
      expect(TenvioPackageStatus.fromJson('DROP_OFF_FAILED'), TenvioPackageStatus.dropoffFailed);
      expect(TenvioPackageStatus.fromJson('NOPE'), TenvioPackageStatus.unknown);
      expect(TenvioPackageStatus.values, hasLength(12));
    });

    test('TenvioPackageStatus round trips every known value', () {
      for (final value in TenvioPackageStatus.values.where((e) => e != TenvioPackageStatus.unknown)) {
        expect(TenvioPackageStatus.fromJson(value.toJson()), value);
      }
    });

    test('TenvioDispatchGuideStatus round trips every known value', () {
      for (final value in TenvioDispatchGuideStatus.values.where((e) => e != TenvioDispatchGuideStatus.unknown)) {
        expect(TenvioDispatchGuideStatus.fromJson(value.toJson()), value);
      }
      expect(TenvioDispatchGuideStatus.waitingLoad.toJson(), 'WAITING_LOAD');
      expect(TenvioDispatchGuideStatus.fromJson('NOPE'), TenvioDispatchGuideStatus.unknown);
    });

    test('TenvioItemLocation round trips and falls back to unknown', () {
      expect(TenvioItemLocation.inWarehouse.toJson(), 'IN_WAREHOUSE');
      expect(TenvioItemLocation.fromJson('AT_CUSTOMER'), TenvioItemLocation.atCustomer);
      expect(TenvioItemLocation.fromJson('NOPE'), TenvioItemLocation.unknown);
    });

    test('statuses use Color literals', () {
      expect(TenvioOrderStatus.pending.color, const Color(0xFFFF9800));
      expect(TenvioPackageStatus.delivered.color, const Color(0xFF4CAF50));
      expect(TenvioPackageStatus.dropoffFailed.color, const Color(0xFFF44336));
      expect(TenvioDispatchGuideStatus.checking.color, const Color(0xFF2196F3));
      expect(TenvioDispatchGuideStatus.draft.color, const Color(0xFF9E9E9E));
    });
  });

  group('Tenvio enums without unknown member', () {
    test('TenvioItemStatus round trips and answers null for an unknown value', () {
      for (final value in TenvioItemStatus.values) {
        expect(TenvioItemStatus.fromJson(value.toJson()), value);
      }
      expect(TenvioItemStatus.available.toJson(), 'AVAILABLE');
      expect(TenvioItemStatus.fromJson('NOPE'), isNull);
    });

    test('TenvioOrderPhotoStatus round trips and answers null for an unknown value', () {
      expect(TenvioOrderPhotoStatus.values.map((e) => e.toJson()), ['PROCESSING', 'FINISHED', 'OTHER']);
      expect(TenvioOrderPhotoStatus.fromJson('OTHER'), TenvioOrderPhotoStatus.other);
      expect(TenvioOrderPhotoStatus.fromJson('NOPE'), isNull);
    });

    test('LabelFormat has the STANDARD value only', () {
      expect(LabelFormat.values, [LabelFormat.standard]);
      expect(LabelFormat.standard.toJson(), 'STANDARD');
      expect(LabelFormat.fromJson('STANDARD'), LabelFormat.standard);
      expect(LabelFormat.fromJson('NOPE'), isNull);
    });

    test('TenvioDestinationType round trips, has an icon and a color', () {
      const wire = {
        TenvioDestinationType.warehouse: 'TENVIO_WAREHOUSE',
        TenvioDestinationType.user: 'TENVIO_USER',
        TenvioDestinationType.unregisteredUser: 'UNREGISTERED_USER',
      };
      wire.forEach((value, json) {
        expect(value.toJson(), json);
        expect(TenvioDestinationType.fromJson(json), value);
        expect(value.icon, isNotNull);
        expect(value.color, isA<Color>());
      });
      expect(TenvioDestinationType.fromJson('NOPE'), isNull);
    });
  });

  group('TenvioPropertyDataType', () {
    test('uses the MULTIPLE_CHOICES wire value for multipleChoices', () {
      expect(TenvioPropertyDataType.multipleChoices.toJson(), 'MULTIPLE_CHOICES');
      expect(TenvioPropertyDataType.fromJson('MULTIPLE_CHOICES'), TenvioPropertyDataType.multipleChoices);
    });

    test('round trips every value and falls back to string', () {
      for (final value in TenvioPropertyDataType.values) {
        expect(TenvioPropertyDataType.fromJson(value.toJson()), value);
      }
      expect(TenvioPropertyDataType.dateTime.toJson(), 'DATETIME');
      expect(TenvioPropertyDataType.fromJson('NOPE'), TenvioPropertyDataType.string);
    });
  });
}
